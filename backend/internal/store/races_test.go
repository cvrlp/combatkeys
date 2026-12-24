package store_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var raceStart = time.Date(2026, 12, 11, 9, 30, 0, 0, time.UTC)

var raceEvents = []engine.Keystroke{
	{Key: "t", T: 412},
	{Key: "h", T: 530},
	{Key: "e", T: 611},
}

func finisher(playerID uuid.UUID, position int, durationMs int64) store.NewRaceParticipant {
	return store.NewRaceParticipant{
		PlayerID: playerID,
		Position: position,
		Stats:    engine.Stats{DurationMs: durationMs, WPM: 60, RawWPM: 64, Accuracy: 0.95, Progress: 1},
		Events:   raceEvents,
		Checks:   passed(),
	}
}

func newRace(participants ...store.NewRaceParticipant) store.NewRace {
	return store.NewRace{
		ID:           uuid.New(),
		RoomCode:     "K7M2QX",
		Kind:         "private",
		TextID:       textA.ID,
		RulesVersion: engine.RulesVersion,
		StartedAt:    raceStart,
		FinishedAt:   raceStart.Add(45 * time.Second),
		Participants: participants,
	}
}

func saveRace(t *testing.T, s *store.Store, r store.NewRace) {
	t.Helper()
	if err := s.SaveRace(t.Context(), r, nil); err != nil {
		t.Fatalf("SaveRace: %v", err)
	}
}

type participantRow struct {
	PlayerID     uuid.UUID
	Position     *int32
	FinishedAt   *time.Time
	DidNotFinish bool
}

func (p participantRow) String() string {
	position, finished := "none", "none"
	if p.Position != nil {
		position = fmt.Sprint(*p.Position)
	}
	if p.FinishedAt != nil {
		finished = p.FinishedAt.Sub(raceStart).String()
	}
	return fmt.Sprintf("%s position=%s finished=%s dnf=%t", p.PlayerID, position, finished, p.DidNotFinish)
}

func participants(t *testing.T, pool *pgxpool.Pool, raceID uuid.UUID) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `
		SELECT player_id, position, finished_at, did_not_finish FROM race_participants
		WHERE race_id = $1 ORDER BY position NULLS LAST`, raceID)
	if err != nil {
		t.Fatal(err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[participantRow])
	if err != nil {
		t.Fatal(err)
	}
	lines := make([]string, len(found))
	for i, p := range found {
		lines[i] = p.String()
	}
	return lines
}

func TestSaveRace(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	a, b, c := newPlayer(t, s), newPlayer(t, s), newPlayer(t, s)
	race := newRace(finisher(a.ID, 1, 30_000), finisher(b.ID, 2, 41_500), store.NewRaceParticipant{PlayerID: c.ID})
	saveRace(t, s, race)

	var code, kind, textID string
	var startedAt, finishedAt time.Time
	err := pool.QueryRow(ctx, "SELECT room_code, kind, text_id, started_at, finished_at FROM races WHERE id = $1", race.ID).
		Scan(&code, &kind, &textID, &startedAt, &finishedAt)
	if err != nil {
		t.Fatal(err)
	}
	if code != race.RoomCode || kind != race.Kind || textID != race.TextID ||
		!startedAt.Equal(race.StartedAt) || !finishedAt.Equal(race.FinishedAt) {
		t.Errorf("race row: %s %s %s %v %v, want it to match %+v", code, kind, textID, startedAt, finishedAt, race)
	}

	got := participants(t, pool, race.ID)
	want := []string{
		a.ID.String() + " position=1 finished=30s dnf=false",
		b.ID.String() + " position=2 finished=41.5s dnf=false",
		c.ID.String() + " position=none finished=none dnf=true",
	}
	if !slices.Equal(got, want) {
		t.Errorf("participants:\n got %q\nwant %q", got, want)
	}

	results, err := s.ResultsByPlayer(ctx, a.ID, store.ResultFilter{Limit: 10})
	if err != nil || len(results) != 1 {
		t.Fatalf("a's results: %v, %v; want exactly one", results, err)
	}
	res, first := results[0], race.Participants[0]
	if res.Mode != "race" || res.RaceID == nil || *res.RaceID != race.ID || res.TextID == nil || *res.TextID != race.TextID ||
		res.RulesVersion != engine.RulesVersion || res.IdempotencyKey != nil || res.VsGhosts ||
		res.Wpm != first.Stats.WPM || res.RawWpm != first.Stats.RawWPM || res.Accuracy != first.Stats.Accuracy ||
		int64(res.DurationMs) != first.Stats.DurationMs {
		t.Errorf("a's result %+v, want it to match %+v in race %s", res, first, race.ID)
	}
	if events, err := s.Keystrokes(ctx, res.ID); err != nil || !slices.Equal(events, raceEvents) {
		t.Errorf("a's keystrokes = %v, %v; want %v", events, err, raceEvents)
	}

	if results, err := s.ResultsByPlayer(ctx, c.ID, store.ResultFilter{Limit: 10}); err != nil || len(results) != 0 {
		t.Errorf("c did not finish but has results %v, %v", results, err)
	}
	for table, want := range map[string]int{"results": 2, "keystrokes": 2, "anticheat_jobs": 2} {
		if n := countRows(t, pool, table); n != want {
			t.Errorf("%d rows in %s, want %d: one for each finisher", n, table, want)
		}
	}
}

func TestSaveRaceIsAllOrNothing(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	a := newPlayer(t, s)

	b := newPlayer(t, s)

	race := newRace(finisher(a.ID, 1, 30_000), finisher(b.ID, 1, 41_500))
	if err := s.SaveRace(t.Context(), race, nil); err == nil {
		t.Fatal("SaveRace succeeded although two racers share position 1")
	}
	for _, table := range []string{"races", "race_participants", "results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 0 {
			t.Errorf("%d rows in %s after the failed save, want 0", n, table)
		}
	}
}

func ghost(source store.Result, position int, durationMs int64) store.NewRaceParticipant {
	p := finisher(uuid.Nil, position, durationMs)
	p.Ghost, p.GhostResultID = true, source.ID
	return p
}

func ghostSource(t *testing.T, pool *pgxpool.Pool, race store.NewRace) (source *uuid.UUID) {
	t.Helper()
	var position int32
	var finishedAt time.Time
	err := pool.QueryRow(t.Context(), `
		SELECT ghost_result_id, position, finished_at FROM race_participants
		WHERE race_id = $1 AND is_ghost AND player_id IS NULL AND NOT did_not_finish`, race.ID).
		Scan(&source, &position, &finishedAt)
	if err != nil {
		t.Fatalf("the ghost's row: %v", err)
	}
	if position != 1 || !finishedAt.Equal(raceStart.Add(30*time.Second)) {
		t.Errorf("the ghost is in place %d at %v, want 1 after 30s", position, finishedAt)
	}
	return source
}

func TestSaveRaceWithAGhost(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	recorder, racer := newPlayer(t, s), newPlayer(t, s)
	recording := record(t, s, recorder, textA, 60)
	race := newRace(ghost(recording, 1, 30_000), finisher(racer.ID, 2, 41_500))
	saveRace(t, s, race)

	if source := ghostSource(t, pool, race); source == nil || *source != recording.ID {
		t.Errorf("the ghost's source is %v, want %v", source, recording.ID)
	}
	results, err := s.ResultsByPlayer(t.Context(), racer.ID, store.ResultFilter{Limit: 10})
	if err != nil || len(results) != 1 || !results[0].VsGhosts {
		t.Errorf("the racer's results %+v, %v; want one, marked as raced against ghosts", results, err)
	}
	if n := countRows(t, pool, "results"); n != 2 {
		t.Errorf("%d results, want 2: the recording and the racer's", n)
	}

	if err := s.DeletePlayer(t.Context(), recorder.ID); err != nil {
		t.Fatal(err)
	}
	if source := ghostSource(t, pool, race); source != nil {
		t.Errorf("the ghost's source is %v after its player deleted their data, want none", source)
	}
}

func TestAGhostWhosePlayerLeftDuringTheRace(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	recorder, racer := newPlayer(t, s), newPlayer(t, s)
	recording := record(t, s, recorder, textA, 60)
	if err := s.DeletePlayer(t.Context(), recorder.ID); err != nil {
		t.Fatal(err)
	}

	race := newRace(ghost(recording, 1, 30_000), finisher(racer.ID, 2, 41_500))
	saveRace(t, s, race)
	if source := ghostSource(t, pool, race); source != nil {
		t.Errorf("the ghost's source is %v, want none", source)
	}
}

func TestDeletePlayerLeavesTheRace(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	a, b := newPlayer(t, s), newPlayer(t, s)
	saveRace(t, s, newRace(finisher(a.ID, 1, 30_000), finisher(b.ID, 2, 41_500)))

	if err := s.DeletePlayer(t.Context(), a.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"races", "race_participants", "results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 1 {
			t.Errorf("%d rows in %s, want 1: the race and b's rows", n, table)
		}
	}
}

func TestSaveRaceLeavesOutADeletedPlayer(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		annPosition int
		bobPosition int
	}{
		"she finished first": {1, 2},
		"she did not finish": {0, 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, pool := newStore(t)
			syncTexts(t, s, textA)
			ann, bob := newPlayer(t, s), newPlayer(t, s)
			annRaced := store.NewRaceParticipant{PlayerID: ann.ID}
			if tc.annPosition != 0 {
				annRaced = finisher(ann.ID, tc.annPosition, 30_000)
			}
			race := newRace(annRaced, finisher(bob.ID, tc.bobPosition, 41_500))
			if err := s.DeletePlayer(t.Context(), ann.ID); err != nil {
				t.Fatal(err)
			}

			saveRace(t, s, race)

			want := []string{fmt.Sprintf("%s position=%d finished=41.5s dnf=false", bob.ID, tc.bobPosition)}
			if got := participants(t, pool, race.ID); !slices.Equal(got, want) {
				t.Errorf("participants:\n got %q\nwant %q", got, want)
			}
			for table, want := range map[string]int{"results": 1, "keystrokes": 1, "anticheat_jobs": 1} {
				if n := countRows(t, pool, table); n != want {
					t.Errorf("%d rows in %s, want %d: Bob's", n, table, want)
				}
			}
		})
	}
}

func TestRaceConstraints(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	a, other := newPlayer(t, s), newPlayer(t, s)
	race := newRace(finisher(a.ID, 1, 30_000))
	saveRace(t, s, race)

	const result = "INSERT INTO results (player_id, text_id, mode, race_id, rules_version, wpm, raw_wpm, accuracy, duration_ms) VALUES ($1, $2, $3, $4, 1, 60, 64, 0.95, 30000)"
	const participant = "INSERT INTO race_participants (race_id, player_id, position, finished_at, did_not_finish) VALUES ($1, $2, $3, $4, $5)"
	const ghostRow = "INSERT INTO race_participants (race_id, player_id, is_ghost, ghost_result_id, position, finished_at, did_not_finish) VALUES ($1, $2, $3, $4, 2, now(), false)"
	const newRaceRow = "INSERT INTO races (id, room_code, kind, text_id, started_at, finished_at) VALUES (gen_random_uuid(), 'K7M2QX', $1, $2, $3, $4)"
	finishedAt := raceStart.Add(40 * time.Second)
	recording := record(t, s, other, textA, 60)

	cases := map[string]struct {
		sql  string
		args []any
	}{
		"a race result with no race":       {result, []any{a.ID, textA.ID, "race", nil}},
		"a solo result with a race":        {result, []any{a.ID, textA.ID, "solo", race.ID}},
		"a finisher with no position":      {participant, []any{race.ID, other.ID, nil, finishedAt, false}},
		"a finisher with no finish time":   {participant, []any{race.ID, other.ID, 2, nil, false}},
		"did not finish with a position":   {participant, []any{race.ID, other.ID, 2, nil, true}},
		"did not finish with a time":       {participant, []any{race.ID, other.ID, nil, finishedAt, true}},
		"a ghost that is also a player":    {ghostRow, []any{race.ID, other.ID, true, nil}},
		"a racer who is nobody":            {ghostRow, []any{race.ID, nil, false, nil}},
		"a player with a recording":        {ghostRow, []any{race.ID, other.ID, false, recording.ID}},
		"position 0":                       {participant, []any{race.ID, other.ID, 0, finishedAt, false}},
		"two players in one position":      {participant, []any{race.ID, other.ID, 1, finishedAt, false}},
		"the same player twice":            {participant, []any{race.ID, a.ID, 2, finishedAt, false}},
		"a race that ends before it began": {newRaceRow, []any{"private", textA.ID, raceStart, raceStart.Add(-time.Second)}},
		"an unknown kind of race":          {newRaceRow, []any{"ranked", textA.ID, raceStart, raceStart}},
	}
	for name, c := range cases {
		_, err := pool.Exec(t.Context(), c.sql, c.args...)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || !strings.HasPrefix(pgErr.Code, "23") {
			t.Errorf("%s: err = %v, want the database to reject it with a constraint violation (SQLSTATE 23...)", name, err)
		}
	}
}

func outcomesOf(t *testing.T, s *store.Store, r store.NewRace) map[uuid.UUID]store.RaceOutcome {
	t.Helper()
	outcomes, err := s.RaceOutcomes(t.Context(), r.ID)
	if err != nil {
		t.Fatalf("RaceOutcomes: %v", err)
	}
	return outcomes
}

func TestRaceOutcomesShowRatingChanges(t *testing.T) {
	t.Parallel()
	s, _, ann, ben := twoAccounts(t)
	guest := newPlayer(t, s)
	first := quickRace(placed(ann, 1), placed(ben, 2), placed(guest, 3))
	saveRatedRace(t, s, first, tenPointsFrom(ben, ann))

	outcomes := outcomesOf(t, s, first)
	if len(outcomes) != 3 {
		t.Fatalf("%d outcomes, want 3", len(outcomes))
	}
	if got, want := outcomes[ann.ID].Rating, (&store.RatingChange{Before: 1000, After: 1010, Races: 1}); !reflect.DeepEqual(got, want) {
		t.Errorf("Ann's rating change %+v, want %+v", got, want)
	}
	if got := outcomes[guest.ID].Rating; got != nil {
		t.Errorf("a guest's rating change %+v, want none", got)
	}

	friendly := newRace(placed(ann, 1), placed(ben, 2))
	saveRace(t, s, friendly)
	if got := outcomesOf(t, s, friendly)[ann.ID].Rating; got != nil {
		t.Errorf("a private race's rating change %+v, want none", got)
	}
}

func TestRaceOutcomesRememberEarlierRaces(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	typed := func(wpm, accuracy float64) store.NewRace {
		p := placed(ann, 1)
		p.Stats.WPM, p.Stats.Accuracy = wpm, accuracy
		return newRace(p, placed(ben, 2))
	}
	check := func(what string, r store.NewRace, want *store.PastRaces) {
		t.Helper()
		if got := outcomesOf(t, s, r)[ann.ID].Past; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, want %+v", what, got, want)
		}
	}

	first, second, third := typed(80, 0.99), typed(90, 0.97), typed(70, 0.95)
	saveRace(t, s, first)
	check("the first race", first, nil)

	_, err := pool.Exec(t.Context(), "UPDATE results SET created_at = now() - interval '8 days'")
	if err != nil {
		t.Fatal(err)
	}
	saveRace(t, s, second)
	check("a race after a week away", second, &store.PastRaces{BestWPM: 80, LastWPM: 80})
	saveRace(t, s, third)
	check("the third race", third, &store.PastRaces{BestWPM: 90, LastWPM: 90, WeekAccuracy: 0.97})

	saveResult(t, s, newResult(ann.ID, "a-typing-test"))
	fourth := typed(60, 0.9)
	saveRace(t, s, fourth)
	check("a race after a typing test", fourth, &store.PastRaces{BestWPM: 90, LastWPM: 70, WeekAccuracy: 0.97})
}

func TestRaceOutcomesLeaveGhostsOut(t *testing.T) {
	t.Parallel()
	s, _, ann, _ := twoAccounts(t)
	recording := saveResult(t, s, newResult(newPlayer(t, s).ID, "a-recording"))
	race := quickRace(placed(ann, 1), store.NewRaceParticipant{Ghost: true, GhostResultID: recording.ID, Position: 2})
	saveRace(t, s, race)
	outcomes := outcomesOf(t, s, race)
	if len(outcomes) != 1 || outcomes[ann.ID] != (store.RaceOutcome{}) {
		t.Errorf("outcomes %+v, want only Ann's, with nothing to tell", outcomes)
	}
}
