package store_test

import (
	"bytes"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var sampleEvents = []engine.Keystroke{
	{Key: "t", T: 0},
	{Key: "x", T: 90},
	{Key: engine.Backspace, T: 180},
	{Key: "h", T: 260},
}

func newResult(playerID uuid.UUID, key string) store.NewResult {
	return store.NewResult{
		PlayerID:       playerID,
		TextID:         &textA.ID,
		Mode:           "solo",
		IdempotencyKey: key,
		RulesVersion:   engine.RulesVersion,
		Stats:          engine.Stats{DurationMs: 260, WPM: 92.3, RawWPM: 138.5, Accuracy: 0.6667, Progress: 0.1},
		Events:         sampleEvents,
		Checks:         passed(),
	}
}

func newWordsResult(playerID uuid.UUID, mode string, length int) store.NewResult {
	r := newResult(playerID, uuid.NewString())
	r.TextID = nil
	r.Mode = mode
	r.TestLength = &length
	r.Words = []string{"that", "river", "small"}
	r.RulesVersion = engine.WordsRulesVersion
	return r
}

func newPlayer(t *testing.T, s *store.Store) store.Player {
	t.Helper()
	p, _ := createGuest(t, s, time.Now().Add(time.Hour))
	return p
}

func saveResult(t *testing.T, s *store.Store, r store.NewResult) store.Result {
	t.Helper()
	res, created, err := s.SaveResult(t.Context(), r)
	if err != nil || !created {
		t.Fatalf("SaveResult: created %v, err %v; want a new result", created, err)
	}
	return res
}

func countRows(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func openConnections(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	conns := make([]*pgxpool.Conn, n)
	for i := range conns {
		c, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		conns[i] = c
	}
	for _, c := range conns {
		c.Release()
	}
}

func resultIDs(results []store.Result) []uuid.UUID {
	ids := make([]uuid.UUID, len(results))
	for i, r := range results {
		ids[i] = r.ID
	}
	return ids
}

func TestSaveResult(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	want := newResult(p.ID, "key-1")

	res := saveResult(t, s, want)
	if res.PlayerID != p.ID || res.TextID == nil || *res.TextID != textA.ID || res.TestLength != nil || res.Mode != "solo" || res.RulesVersion != engine.RulesVersion ||
		res.Wpm != want.Stats.WPM || res.RawWpm != want.Stats.RawWPM || res.Accuracy != want.Stats.Accuracy ||
		int64(res.DurationMs) != want.Stats.DurationMs || res.VsGhosts ||
		res.IdempotencyKey == nil || *res.IdempotencyKey != "key-1" {
		t.Errorf("saved %+v, want it to match %+v", res, want)
	}

	events, err := s.Keystrokes(ctx, res.ID)
	if err != nil || !slices.Equal(events, want.Events) {
		t.Errorf("Keystrokes = %v, %v; want %v", events, err, want.Events)
	}
	var eventCount int
	var words *string
	if err := pool.QueryRow(ctx, "SELECT event_count, words FROM keystrokes WHERE result_id = $1", res.ID).Scan(&eventCount, &words); err != nil {
		t.Fatal(err)
	}
	if eventCount != len(want.Events) || words != nil {
		t.Errorf("event_count = %d and words = %v, want %d and none", eventCount, words, len(want.Events))
	}

	var status string
	var processedAt *time.Time
	if err := pool.QueryRow(ctx, "SELECT status, processed_at FROM anticheat_jobs WHERE result_id = $1", res.ID).Scan(&status, &processedAt); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || processedAt != nil {
		t.Errorf("anticheat job: status %q, processed_at %v; want pending and not processed", status, processedAt)
	}

	if _, err := s.Keystrokes(ctx, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Keystrokes of an unknown result: err = %v, want ErrNotFound", err)
	}
}

func TestSaveWordsResult(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	p := newPlayer(t, s)

	for mode, length := range map[string]int{"time": 60, "words": 25} {
		want := newWordsResult(p.ID, mode, length)
		res := saveResult(t, s, want)
		if res.Mode != mode || res.TextID != nil || res.TestLength == nil || int(*res.TestLength) != length || res.RulesVersion != engine.WordsRulesVersion {
			t.Errorf("saved %+v, want mode %s, length %d and no text", res, mode, length)
		}

		events, err := s.Keystrokes(t.Context(), res.ID)
		if err != nil || !slices.Equal(events, want.Events) {
			t.Errorf("%s: Keystrokes = %v, %v; want %v", mode, events, err, want.Events)
		}
		var words string
		if err := pool.QueryRow(t.Context(), "SELECT words FROM keystrokes WHERE result_id = $1", res.ID).Scan(&words); err != nil {
			t.Fatal(err)
		}
		if words != "that river small" {
			t.Errorf("%s: words %q, want the words in the order they were typed against", mode, words)
		}
	}
}

func TestDatabaseRefusesMixedUpResults(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)

	cases := []struct {
		name       string
		constraint string
		change     func(r *store.NewResult)
	}{
		{"a time test with a text", "results_text_unless_words", func(r *store.NewResult) { r.Mode, r.TestLength = "time", new(60) }},
		{"a passage without a text", "results_text_unless_words", func(r *store.NewResult) { r.TextID = nil }},
		{"a words test without a length", "results_length_only_for_words", func(r *store.NewResult) { r.Mode, r.TextID = "words", nil }},
		{"a passage with a length", "results_length_only_for_words", func(r *store.NewResult) { r.TestLength = new(60) }},
		{"an unknown mode", "results_mode_check", func(r *store.NewResult) { r.Mode = "zen" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newResult(p.ID, uuid.NewString())
			c.change(&r)
			_, _, err := s.SaveResult(t.Context(), r)
			if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != c.constraint {
				t.Errorf("SaveResult: %v, want it refused by %s", err, c.constraint)
			}
		})
	}
	if n := countRows(t, pool, "results"); n != 0 {
		t.Errorf("%d results saved, want 0", n)
	}
}

func TestSaveResultIsIdempotent(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	r := newResult(p.ID, "retry-me")

	const attempts = 4
	openConnections(t, pool, attempts)
	ids := make([]uuid.UUID, attempts)
	created := make([]bool, attempts)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			<-start
			res, c, err := s.SaveResult(t.Context(), r)
			if err != nil {
				t.Errorf("attempt %d: %v", i, err)
			}
			ids[i], created[i] = res.ID, c
		})
	}
	close(start)
	wg.Wait()

	news := 0
	for i := range attempts {
		if created[i] {
			news++
		}
		if ids[i] != ids[0] {
			t.Errorf("attempt %d got result %s, attempt 0 got %s", i, ids[i], ids[0])
		}
	}
	if news != 1 {
		t.Errorf("%d attempts created a result, want exactly 1", news)
	}
	for _, table := range []string{"results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 1 {
			t.Errorf("%d rows in %s, want 1", n, table)
		}
	}

	other := newPlayer(t, s)
	if res := saveResult(t, s, newResult(other.ID, "retry-me")); res.ID == ids[0] {
		t.Error("another player's save with the same key returned the first player's result")
	}
}

func TestSaveResultIsAllOrNothing(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)

	_, err := pool.Exec(t.Context(), `
		CREATE FUNCTION fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected failure'; END $$;
		CREATE TRIGGER fail_anticheat_jobs BEFORE INSERT ON anticheat_jobs FOR EACH ROW EXECUTE FUNCTION fail();
	`)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := s.SaveResult(t.Context(), newResult(p.ID, "key-1")); err == nil {
		t.Fatal("SaveResult succeeded although its anticheat job could not be written")
	}
	for _, table := range []string{"results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 0 {
			t.Errorf("%d rows in %s after the failed save, want 0", n, table)
		}
	}
}

func TestResultsByPlayer(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	other := newPlayer(t, s)

	var want []uuid.UUID
	for _, key := range []string{"first", "second", "third"} {
		want = append(want, saveResult(t, s, newResult(p.ID, key)).ID)
	}
	slices.Reverse(want)
	saveResult(t, s, newResult(other.ID, "first"))

	got, err := s.ResultsByPlayer(ctx, p.ID, store.ResultFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(got); !slices.Equal(ids, want) {
		t.Errorf("results %v, want %v: newest first, only this player's", ids, want)
	}

	got, err = s.ResultsByPlayer(ctx, p.ID, store.ResultFilter{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(got); !slices.Equal(ids, want[:2]) {
		t.Errorf("with limit 2: results %v, want %v", ids, want[:2])
	}
}

func TestResultsByPlayerFilters(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	passage := saveResult(t, s, newResult(p.ID, "passage"))
	sixty := saveResult(t, s, newWordsResult(p.ID, "time", 60))
	fifteen := saveResult(t, s, newWordsResult(p.ID, "time", 15))
	words := saveResult(t, s, newWordsResult(p.ID, "words", 25))
	saveRace(t, s, newRace(finisher(p.ID, 1, 40_000)))
	saveResult(t, s, newWordsResult(newPlayer(t, s).ID, "time", 60))

	cases := []struct {
		name   string
		filter store.ResultFilter
		want   []uuid.UUID
	}{
		{"time tests", store.ResultFilter{Mode: new("time")}, []uuid.UUID{fifteen.ID, sixty.ID}},
		{"60-second tests", store.ResultFilter{Mode: new("time"), Length: new(60)}, []uuid.UUID{sixty.ID}},
		{"a length alone", store.ResultFilter{Length: new(25)}, []uuid.UUID{words.ID}},
		{"passages", store.ResultFilter{Mode: new("solo")}, []uuid.UUID{passage.ID}},
		{"a length no test has", store.ResultFilter{Mode: new("time"), Length: new(25)}, []uuid.UUID{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.filter.Limit = 10
			got, err := s.ResultsByPlayer(t.Context(), p.ID, c.filter)
			if err != nil {
				t.Fatal(err)
			}
			if ids := resultIDs(got); !slices.Equal(ids, c.want) {
				t.Errorf("results %v, want %v", ids, c.want)
			}
		})
	}

	races, err := s.ResultsByPlayer(t.Context(), p.ID, store.ResultFilter{Mode: new("race"), Limit: 10})
	if err != nil || len(races) != 1 || races[0].Mode != "race" {
		t.Errorf("races = %+v, %v; want the one race", races, err)
	}
}

func TestResultsByPlayerPagesThroughEqualTimes(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	var want []uuid.UUID
	for _, key := range []string{"a", "b", "c", "d"} {
		want = append(want, saveResult(t, s, newResult(p.ID, key)).ID)
	}
	if _, err := pool.Exec(ctx, "UPDATE results SET created_at = $1 WHERE player_id = $2", raceStart, p.ID); err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(want, func(a, b uuid.UUID) int { return bytes.Compare(b[:], a[:]) })

	var got []uuid.UUID
	filter := store.ResultFilter{Limit: 1}
	for range len(want) + 1 {
		page, err := s.ResultsByPlayer(ctx, p.ID, filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(page) == 0 {
			break
		}
		got = append(got, page[0].ID)
		filter.Before = &store.ResultCursor{CreatedAt: page[0].CreatedAt, ID: page[0].ID}
	}
	if !slices.Equal(got, want) {
		t.Errorf("one at a time: %v, want %v: every result once, by id when the times are equal", got, want)
	}
}

func TestDeletePlayerRemovesEverything(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	other := newPlayer(t, s)
	saveResult(t, s, newResult(p.ID, "key-1"))
	saveResult(t, s, newResult(other.ID, "key-1"))

	if err := s.DeletePlayer(t.Context(), p.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"players", "sessions", "results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 1 {
			t.Errorf("%d rows in %s, want 1: only the other player's", n, table)
		}
	}
}

func TestPreviousBest(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	p, rival := newPlayer(t, s), newPlayer(t, s)
	at := func(player store.Player, mode string, length int, wpm float64) store.Result {
		r := newWordsResult(player.ID, mode, length)
		r.Stats.WPM = wpm
		return saveResult(t, s, r)
	}
	check := func(what string, res store.Result, want float64) {
		t.Helper()
		got, err := s.PreviousBest(t.Context(), res)
		if err != nil {
			t.Fatal(err)
		}
		if want == 0 && got != nil || want != 0 && (got == nil || *got != want) {
			t.Errorf("%s: previous best %v, want %v", what, got, want)
		}
	}

	at(rival, "time", 60, 150)
	first := at(p, "time", 60, 80)
	second := at(p, "time", 60, 90)
	at(p, "time", 30, 120)
	at(p, "words", 50, 130)
	third := at(p, "time", 60, 85)

	check("the first test", first, 0)
	check("the second test", second, 80)
	check("a slower test", third, 90)
	check("the second test, asked again later", second, 80)
	check("a passage", saveResult(t, s, newResult(p.ID, "passage-1")), 0)
	check("a second passage", saveResult(t, s, newResult(p.ID, "passage-2")), 0)
}
