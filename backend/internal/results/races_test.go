package results_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func privateRace(participants ...store.NewRaceParticipant) store.NewRace {
	startedAt := time.Date(2026, 12, 11, 9, 30, 0, 0, time.UTC)
	return store.NewRace{
		ID:           uuid.New(),
		RoomCode:     "K7M2QX",
		Kind:         "private",
		TextID:       fox.ID,
		RulesVersion: engine.RulesVersion,
		StartedAt:    startedAt,
		FinishedAt:   startedAt.Add(45 * time.Second),
		Participants: participants,
	}
}

func quickRace(participants ...store.NewRaceParticipant) store.NewRace {
	r := privateRace(participants...)
	r.Kind = "public"
	return r
}

func finisher(p store.Player, position int, gaps []int64, durationMs int64) store.NewRaceParticipant {
	return store.NewRaceParticipant{
		PlayerID: p.ID,
		Position: position,
		Stats:    engine.Stats{DurationMs: durationMs, WPM: 60, RawWPM: 64, Accuracy: 0.95, Progress: 1},
		Events:   keysWithGaps(gaps),
	}
}

func placed(p store.Player, position int) store.NewRaceParticipant {
	return finisher(p, position, personGaps, int64(30_000+position))
}

func scripted(p store.Player, position int) store.NewRaceParticipant {
	return finisher(p, position, evenGaps, int64(30_000+position))
}

func leaver(p store.Player) store.NewRaceParticipant {
	return store.NewRaceParticipant{PlayerID: p.ID}
}

func ghostOf(t *testing.T, svc *results.Service, p store.Player, position int) store.NewRaceParticipant {
	t.Helper()
	recording, err := svc.SubmitPassage(t.Context(), submission(p.ID, typed(fox.Body, 150)), fox.ID)
	if err != nil {
		t.Fatal(err)
	}
	return store.NewRaceParticipant{
		Ghost:         true,
		GhostResultID: recording.Result.ID,
		Position:      position,
		Stats:         engine.Stats{DurationMs: int64(30_000 + position), WPM: 80, RawWPM: 80, Accuracy: 1, Progress: 1},
	}
}

func saveRace(t *testing.T, svc *results.Service, r store.NewRace) {
	t.Helper()
	if err := svc.SaveRace(t.Context(), r); err != nil {
		t.Fatalf("SaveRace: %v", err)
	}
}

func wantRating(t *testing.T, pool *pgxpool.Pool, p store.Player, want float64, races, wins int) {
	t.Helper()
	var got float64
	var gotRaces, gotWins int
	err := pool.QueryRow(t.Context(), "SELECT race_rating, rated_races, race_wins FROM players WHERE id = $1", p.ID).Scan(&got, &gotRaces, &gotWins)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-want) > 0.01 || gotRaces != races || gotWins != wins {
		t.Errorf("%s: rating %.2f, %d races, %d wins; want %.2f, %d, %d", p.Nickname, got, gotRaces, gotWins, want, races, wins)
	}
}

func wantChange(t *testing.T, st *store.Store, race store.NewRace, p store.Player, want string) {
	t.Helper()
	outcomes, err := st.RaceOutcomes(t.Context(), race.ID)
	if err != nil {
		t.Fatal(err)
	}
	outcome, raced := outcomes[p.ID]
	if !raced {
		t.Fatalf("%s isn't in the race", p.Nickname)
	}
	got := "unrated"
	if outcome.Rating != nil {
		got = fmt.Sprintf("%.0f to %.0f", outcome.Rating.Before, outcome.Rating.After)
	}
	if got != want {
		t.Errorf("%s went %s in the race, want %s", p.Nickname, got, want)
	}
}

func TestRacersAreChecked(t *testing.T) {
	t.Parallel()
	svc, st, _ := setUp(t)
	person, script := newGuest(t, st), newGuest(t, st)
	race := privateRace(finisher(person, 1, personGaps, 4400), finisher(script, 2, evenGaps, 5900))
	saveRace(t, svc, race)

	wantChecks(t, onlyResult(t, st, person.ID), 96.30, "passed")
	wantChecks(t, onlyResult(t, st, script.ID), 100, "too_even")
	if race.Participants[0].Checks != nil {
		t.Error("SaveRace changed the caller's race")
	}
}

func TestQuickRaceRatesAccounts(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben := newAccount(t, st, "Ann"), newAccount(t, st, "Ben")
	first := quickRace(placed(ann, 1), placed(ben, 2))
	saveRace(t, svc, first)
	wantRating(t, pool, ann, 1016, 1, 1)
	wantRating(t, pool, ben, 984, 1, 0)
	wantChange(t, st, first, ann, "1000 to 1016")
	wantChange(t, st, first, ben, "1000 to 984")

	second := quickRace(placed(ben, 1), placed(ann, 2))
	saveRace(t, svc, second)
	wantRating(t, pool, ann, 998.53, 2, 1)
	wantRating(t, pool, ben, 1001.47, 2, 1)
	wantChange(t, st, second, ann, "1016 to 999")
}

func TestPrivateRaceIsntRated(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben := newAccount(t, st, "Ann"), newAccount(t, st, "Ben")
	race := privateRace(placed(ann, 1), placed(ben, 2))
	saveRace(t, svc, race)
	for _, p := range []store.Player{ann, ben} {
		wantRating(t, pool, p, 1000, 0, 0)
		wantChange(t, st, race, p, "unrated")
	}
}

func TestRaceAgainstGhostsAndGuestsIsntRated(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben, guest := newAccount(t, st, "Ann"), newAccount(t, st, "Ben"), newGuest(t, st)
	race := quickRace(placed(ann, 1), placed(guest, 2), ghostOf(t, svc, ben, 3))
	saveRace(t, svc, race)
	for _, p := range []store.Player{ann, ben, guest} {
		wantRating(t, pool, p, 1000, 0, 0)
	}
	wantChange(t, st, race, ann, "unrated")
}

func TestGhostFirstMeansNoWin(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben := newAccount(t, st, "Ann"), newAccount(t, st, "Ben")
	saveRace(t, svc, quickRace(ghostOf(t, svc, ben, 1), placed(ann, 2), placed(ben, 3)))
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)
}

func TestGuestFirstMeansNoWin(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben, guest := newAccount(t, st, "Ann"), newAccount(t, st, "Ben"), newGuest(t, st)
	race := quickRace(placed(guest, 1), placed(ann, 2), placed(ben, 3))
	saveRace(t, svc, race)
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)
	wantRating(t, pool, guest, 1000, 0, 0)
	wantChange(t, st, race, guest, "unrated")
}

func TestLeavingCosts(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben := newAccount(t, st, "Ann"), newAccount(t, st, "Ben")
	race := quickRace(placed(ann, 1), leaver(ben))
	saveRace(t, svc, race)
	wantRating(t, pool, ann, 1016, 1, 1)
	wantRating(t, pool, ben, 984, 1, 0)
	wantChange(t, st, race, ben, "1000 to 984")
}

func TestFailedCheatCheckIsLeftOut(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben, cheat := newAccount(t, st, "Ann"), newAccount(t, st, "Ben"), newAccount(t, st, "Cheat")

	race := quickRace(scripted(cheat, 1), placed(ann, 2), placed(ben, 3))
	saveRace(t, svc, race)
	wantRating(t, pool, cheat, 1000, 0, 0)
	wantChange(t, st, race, cheat, "unrated")
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)

	alone := quickRace(placed(ann, 1), scripted(cheat, 2))
	saveRace(t, svc, alone)
	wantRating(t, pool, ann, 1016, 1, 0)
	wantChange(t, st, alone, ann, "unrated")
}

func TestBannedAndDeletedAreLeftOut(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, ben := newAccount(t, st, "Ann"), newAccount(t, st, "Ben")
	banned, deleted := newAccount(t, st, "Banned"), newAccount(t, st, "Deleted")
	if _, err := st.BanAccount(t.Context(), "Banned", time.Now()); err != nil {
		t.Fatal(err)
	}
	exec(t, pool, "DELETE FROM players WHERE id = $1", deleted.ID)

	saveRace(t, svc, quickRace(placed(banned, 1), placed(deleted, 2), placed(ann, 3), placed(ben, 4)))
	wantRating(t, pool, banned, 1000, 0, 0)
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)

	saveRace(t, svc, quickRace(placed(ann, 1), placed(banned, 2)))
	wantRating(t, pool, ann, 1016, 1, 0)
}

func TestGuestWhoSignedUpIsRated(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	ann, guest := newAccount(t, st, "Ann"), newGuest(t, st)
	race := quickRace(placed(guest, 1), placed(ann, 2))
	signUp(t, st, guest, "Cat")
	saveRace(t, svc, race)
	wantRating(t, pool, guest, 1016, 1, 1)
	wantRating(t, pool, ann, 984, 1, 0)
}
