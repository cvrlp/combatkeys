package store_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var sixtySeconds = store.LeaderboardQuery{Mode: "time", Length: 60, Limit: 10}

func typedFor(t *testing.T, s *store.Store, playerID uuid.UUID, durationMs int64) store.Result {
	t.Helper()
	return saveResult(t, s, scored(newResult(playerID, uuid.NewString()), 50, 0.9, durationMs))
}

func placedAccount(t *testing.T, s *store.Store, name string) store.Player {
	t.Helper()
	p := signedUp(t, s, "uid-"+name, name)
	typedFor(t, s, p.ID, store.MinTypingMs)
	return p
}

func saveTest(t *testing.T, s *store.Store, playerID uuid.UUID, mode string, length int, wpm, accuracy float64) store.Result {
	t.Helper()
	return saveResult(t, s, scored(newWordsResult(playerID, mode, length), wpm, accuracy, 60_000))
}

func madeAt(t *testing.T, pool *pgxpool.Pool, res store.Result, at time.Time) {
	t.Helper()
	exec(t, pool, "UPDATE results SET created_at = $2 WHERE id = $1", res.ID, at)
}

func setHidden(t *testing.T, s *store.Store, playerID uuid.UUID, hidden bool) {
	t.Helper()
	p, err := s.UpdatePlayer(t.Context(), playerID, store.PlayerUpdate{HiddenFromLeaderboards: &hidden})
	if err != nil || p.HiddenFromLeaderboards != hidden {
		t.Fatalf("UpdatePlayer = hidden %v, %v; want %v", p.HiddenFromLeaderboards, err, hidden)
	}
}

func wantLeaderboard(t *testing.T, s *store.Store, q store.LeaderboardQuery, want ...string) {
	t.Helper()
	entries, err := s.Leaderboard(t.Context(), q)
	if err != nil {
		t.Fatalf("Leaderboard: %v", err)
	}
	got := make([]string, len(entries))
	for i, e := range entries {
		got[i] = fmt.Sprintf("#%d %s %g", e.Rank, e.Name, e.Result.Wpm)
	}
	if !slices.Equal(got, want) {
		t.Errorf("leaderboard %q, want %q", got, want)
	}
}

func wantPlaces(t *testing.T, s *store.Store, p store.Player, want ...string) {
	t.Helper()
	places, err := s.Places(t.Context(), p.ID)
	if err != nil {
		t.Fatalf("Places: %v", err)
	}
	got := make([]string, len(places))
	for i, place := range places {
		got[i] = fmt.Sprintf("%s %d #%d", place.Mode, place.Length, place.Rank)
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s's places %q, want %q", p.Nickname, got, want)
	}
}

func TestLeaderboardOrder(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	ann, bob := placedAccount(t, s, "Ann"), placedAccount(t, s, "Bob")
	cat, dan := placedAccount(t, s, "Cat"), placedAccount(t, s, "Dan")
	careless := saveTest(t, s, ann.ID, "time", 60, 100, 0.95)
	later := saveTest(t, s, bob.ID, "time", 60, 100, 0.97)
	earlier := saveTest(t, s, cat.ID, "time", 60, 100, 0.97)
	saveTest(t, s, dan.ID, "time", 60, 101, 0.80)
	madeAt(t, pool, careless, raceStart.Add(-time.Second))
	madeAt(t, pool, later, raceStart.Add(time.Second))
	madeAt(t, pool, earlier, raceStart)

	wantLeaderboard(t, s, sixtySeconds, "#1 Dan 101", "#2 Cat 100", "#3 Bob 100", "#4 Ann 100")
	wantPlaces(t, s, dan, "time 60 #1")
	wantPlaces(t, s, cat, "time 60 #2")
	wantPlaces(t, s, bob, "time 60 #3")
	wantPlaces(t, s, ann, "time 60 #4")
}

func TestLeaderboardTiesAtTheSameInstant(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	players := map[uuid.UUID]store.Player{}
	var ids []uuid.UUID
	for _, name := range []string{"Ann", "Bob", "Cat", "Dan"} {
		p := placedAccount(t, s, name)
		res := saveTest(t, s, p.ID, "time", 60, 100, 0.97)
		madeAt(t, pool, res, raceStart)
		players[res.ID] = p
		ids = append(ids, res.ID)
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })

	var want []string
	for i, id := range ids {
		want = append(want, fmt.Sprintf("#%d %s 100", i+1, players[id].Nickname))
		wantPlaces(t, s, players[id], fmt.Sprintf("time 60 #%d", i+1))
	}
	wantLeaderboard(t, s, sixtySeconds, want...)
}

func TestLeaderboardBestResultEach(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	ann, bob := placedAccount(t, s, "Ann"), placedAccount(t, s, "Bob")
	saveTest(t, s, ann.ID, "time", 60, 80, 0.99)
	best := saveTest(t, s, ann.ID, "time", 60, 90, 0.97)
	saveTest(t, s, ann.ID, "time", 60, 90, 0.95)
	saveTest(t, s, bob.ID, "time", 60, 85, 0.99)

	wantLeaderboard(t, s, sixtySeconds, "#1 Ann 90", "#2 Bob 85")
	entries, err := s.Leaderboard(t.Context(), sixtySeconds)
	if err != nil || entries[0].Result.ID != best.ID {
		t.Errorf("Ann's row shows %v (%v), want the more accurate 90, %v", entries[0].Result.ID, err, best.ID)
	}
}

func TestLeaderboardKeepsListsApart(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	ann, bob := placedAccount(t, s, "Ann"), placedAccount(t, s, "Bob")
	saveTest(t, s, ann.ID, "time", 60, 80, 0.97)
	saveTest(t, s, ann.ID, "time", 15, 95, 0.97)
	saveTest(t, s, ann.ID, "words", 25, 90, 0.97)
	saveTest(t, s, bob.ID, "time", 15, 99, 0.97)
	saveRace(t, s, newRace(finisher(bob.ID, 1, 30_000)))

	wantLeaderboard(t, s, sixtySeconds, "#1 Ann 80")
	wantLeaderboard(t, s, store.LeaderboardQuery{Mode: "time", Length: 15, Limit: 10}, "#1 Bob 99", "#2 Ann 95")
	wantLeaderboard(t, s, store.LeaderboardQuery{Mode: "words", Length: 25, Limit: 10}, "#1 Ann 90")
	wantLeaderboard(t, s, store.LeaderboardQuery{Mode: "words", Length: 10, Limit: 10})
	wantPlaces(t, s, ann, "time 15 #2", "time 60 #1", "words 25 #1")
	wantPlaces(t, s, bob, "time 15 #1")
}

func TestLeaderboardSkipsFailedResults(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	ann, bob, script := placedAccount(t, s, "Ann"), placedAccount(t, s, "Bob"), placedAccount(t, s, "Script")
	for _, p := range []store.Player{ann, script} {
		for _, gaps := range [][]int64{evenGaps, burstGaps} {
			r := scored(newWordsResult(p.ID, "time", 60), 200, 1, 60_000)
			r.Events = keysWithGaps(gaps)
			saveResult(t, s, r)
		}
	}
	saveTest(t, s, ann.ID, "time", 60, 80, 0.97)
	saveTest(t, s, bob.ID, "time", 60, 90, 0.97)

	wantLeaderboard(t, s, sixtySeconds, "#1 Bob 90", "#2 Ann 80")
	wantPlaces(t, s, ann, "time 60 #2")
	wantPlaces(t, s, script)
}

func TestLeaderboardNeedsThirtyMinutes(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	ann := signedUp(t, s, "uid-ann", "Ann")
	saveTest(t, s, ann.ID, "time", 60, 80, 0.97)
	wantLeaderboard(t, s, sixtySeconds)

	saveRace(t, s, newRace(finisher(ann.ID, 1, 40_000)))
	failed := newWordsResult(ann.ID, "words", 50)
	failed.Events = keysWithGaps(evenGaps)
	saveResult(t, s, scored(failed, 90, 1, 100_000))
	removed := typedFor(t, s, ann.ID, 100_000)
	exec(t, pool, "UPDATE results SET removed_at = now() WHERE id = $1", removed.ID)
	typedFor(t, s, ann.ID, 1_499_999)
	typedFor(t, s, newPlayer(t, s).ID, store.MinTypingMs)
	wantLeaderboard(t, s, sixtySeconds)
	wantPlaces(t, s, ann)

	typedFor(t, s, ann.ID, 1)
	wantLeaderboard(t, s, sixtySeconds, "#1 Ann 80")
	wantPlaces(t, s, ann, "time 60 #1")
}

func TestLeaderboardSkipsHiddenGuestsRemovedAndUnchecked(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	ann, hidden := placedAccount(t, s, "Ann"), placedAccount(t, s, "Hidden")
	removed, unchecked := placedAccount(t, s, "Removed"), placedAccount(t, s, "Unchecked")
	guest := newPlayer(t, s)
	typedFor(t, s, guest.ID, store.MinTypingMs)
	saveTest(t, s, ann.ID, "time", 60, 80, 0.97)
	saveTest(t, s, hidden.ID, "time", 60, 120, 0.97)
	saveTest(t, s, guest.ID, "time", 60, 130, 0.97)
	taken := saveTest(t, s, removed.ID, "time", 60, 140, 0.97)
	old := saveTest(t, s, unchecked.ID, "time", 60, 150, 0.97)
	setHidden(t, s, hidden.ID, true)
	exec(t, pool, "UPDATE results SET removed_at = now() WHERE id = $1", taken.ID)
	exec(t, pool, "UPDATE results SET consistency = NULL, cheat_check = NULL WHERE id = $1", old.ID)

	wantLeaderboard(t, s, sixtySeconds, "#1 Ann 80")
	wantPlaces(t, s, ann, "time 60 #1")
	for _, p := range []store.Player{hidden, guest, removed, unchecked} {
		wantPlaces(t, s, p)
	}

	setHidden(t, s, hidden.ID, false)
	wantLeaderboard(t, s, sixtySeconds, "#1 Hidden 120", "#2 Ann 80")
	wantPlaces(t, s, hidden, "time 60 #1")
	wantPlaces(t, s, ann, "time 60 #2")
}

func TestLeaderboardToday(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	ann, bob, cat := placedAccount(t, s, "Ann"), placedAccount(t, s, "Bob"), placedAccount(t, s, "Cat")
	midnight := raceStart
	madeAt(t, pool, saveTest(t, s, ann.ID, "time", 60, 120, 0.97), midnight.Add(-time.Hour))
	madeAt(t, pool, saveTest(t, s, ann.ID, "time", 60, 80, 0.97), midnight.Add(time.Hour))
	madeAt(t, pool, saveTest(t, s, bob.ID, "time", 60, 90, 0.97), midnight)
	madeAt(t, pool, saveTest(t, s, cat.ID, "time", 60, 100, 0.97), midnight.Add(-time.Microsecond))

	today := sixtySeconds
	today.Since = &midnight
	wantLeaderboard(t, s, today, "#1 Bob 90", "#2 Ann 80")
	wantLeaderboard(t, s, sixtySeconds, "#1 Ann 120", "#2 Cat 100", "#3 Bob 90")
	wantPlaces(t, s, bob, "time 60 #3")
}

func TestLeaderboardPages(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	for name, wpm := range map[string]float64{"Ann": 100, "Bob": 90, "Cat": 80} {
		saveTest(t, s, placedAccount(t, s, name).ID, "time", 60, wpm, 0.97)
	}

	wantLeaderboard(t, s, store.LeaderboardQuery{Mode: "time", Length: 60, Limit: 2}, "#1 Ann 100", "#2 Bob 90")
	wantLeaderboard(t, s, store.LeaderboardQuery{Mode: "time", Length: 60, Offset: 2, Limit: 1}, "#3 Cat 80")
	wantLeaderboard(t, s, store.LeaderboardQuery{Mode: "time", Length: 60, Offset: 3, Limit: 1})
}

func TestOnlyAccountsCanHide(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)

	_, err := s.UpdatePlayer(t.Context(), newPlayer(t, s).ID, store.PlayerUpdate{HiddenFromLeaderboards: new(true)})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != "players_only_accounts_hide" {
		t.Errorf("a guest hides: %v, want it refused by players_only_accounts_hide", err)
	}

	ann := signedUp(t, s, "uid-ann", "Ann")
	setHidden(t, s, ann.ID, true)
	if p, err := s.UpdatePlayer(t.Context(), ann.ID, store.PlayerUpdate{GhostConsent: new(true)}); err != nil || !p.HiddenFromLeaderboards {
		t.Errorf("after another change: hidden %v, %v; want still hidden", p.HiddenFromLeaderboards, err)
	}
}
