package store_test

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func quickRace(participants ...store.NewRaceParticipant) store.NewRace {
	r := newRace(participants...)
	r.Kind = "public"
	return r
}

func placed(p store.Player, position int) store.NewRaceParticipant {
	return finisher(p.ID, position, int64(30_000+position))
}

func leaver(p store.Player) store.NewRaceParticipant {
	return store.NewRaceParticipant{PlayerID: p.ID}
}

func scripted(p store.NewRaceParticipant) store.NewRaceParticipant {
	p.Checks = &store.Checks{Consistency: 100, Verdict: "too_even"}
	return p
}

func tenPointsFrom(loser, winner store.Player) store.RateRace {
	return func(current map[uuid.UUID]float64) []store.NewRating {
		return []store.NewRating{
			{PlayerID: winner.ID, Rating: current[winner.ID] + 10, Won: true},
			{PlayerID: loser.ID, Rating: current[loser.ID] - 10},
		}
	}
}

func saveRatedRace(t *testing.T, s *store.Store, r store.NewRace, rate store.RateRace) {
	t.Helper()
	if err := s.SaveRace(t.Context(), r, rate); err != nil {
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

func wantChange(t *testing.T, pool *pgxpool.Pool, race store.NewRace, p store.Player, want string) {
	t.Helper()
	var before, after *float64
	err := pool.QueryRow(t.Context(), "SELECT rating_before, rating_after FROM race_participants WHERE race_id = $1 AND player_id = $2", race.ID, p.ID).Scan(&before, &after)
	if err != nil {
		t.Fatal(err)
	}
	got := "unrated"
	if before != nil && after != nil {
		got = fmt.Sprintf("%.0f to %.0f", *before, *after)
	}
	if got != want {
		t.Errorf("%s went %s in the race, want %s", p.Nickname, got, want)
	}
}

func twoAccounts(t *testing.T) (s *store.Store, pool *pgxpool.Pool, ann, ben store.Player) {
	t.Helper()
	s, pool = newStore(t)
	syncTexts(t, s, textA)
	return s, pool, signedUp(t, s, "uid-ann", "Ann"), signedUp(t, s, "uid-ben", "Ben")
}

func TestNewAccountsStartUnrated(t *testing.T) {
	t.Parallel()
	_, pool, ann, _ := twoAccounts(t)
	wantRating(t, pool, ann, rating.Start, 0, 0)
}

func TestSaveRaceSavesTheNewRatings(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	first, second := quickRace(placed(ann, 1), placed(ben, 2)), quickRace(placed(ben, 1), placed(ann, 2))
	saveRatedRace(t, s, first, tenPointsFrom(ben, ann))
	wantRating(t, pool, ann, 1010, 1, 1)
	wantRating(t, pool, ben, 990, 1, 0)
	saveRatedRace(t, s, second, tenPointsFrom(ann, ben))
	wantRating(t, pool, ann, 1000, 2, 1)
	wantRating(t, pool, ben, 1000, 2, 1)
	wantChange(t, pool, first, ann, "1000 to 1010")
	wantChange(t, pool, second, ann, "1010 to 1000")

	unrated := quickRace(placed(ann, 1), placed(ben, 2))
	saveRace(t, s, unrated)
	wantRating(t, pool, ann, 1000, 2, 1)
	wantChange(t, pool, unrated, ann, "unrated")
}

func TestOnlyAccountsInGoodStandingCanBeRated(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	guest, deleted := newPlayer(t, s), signedUp(t, s, "uid-deleted", "Deleted")
	source := record(t, s, signedUp(t, s, "uid-ghost", "Ghost"), textA, 60)
	ban(t, s, "Ben", raceStart)
	exec(t, pool, "UPDATE players SET race_rating = 1200 WHERE id = $1", ann.ID)
	exec(t, pool, "DELETE FROM players WHERE id = $1", deleted.ID)

	race := quickRace(placed(ann, 1), placed(ben, 2), placed(guest, 3), placed(deleted, 4), ghost(source, 5, 40_000))
	saveRatedRace(t, s, race, func(current map[uuid.UUID]float64) []store.NewRating {
		if want := map[uuid.UUID]float64{ann.ID: 1200}; !maps.Equal(current, want) {
			t.Errorf("ratings to change %v, want only Ann's: %v", current, want)
		}
		return nil
	})
	wantRating(t, pool, ann, 1200, 0, 0)
	wantChange(t, pool, race, ann, "unrated")
}

func TestTwoRacesAtOnce(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	const races = 20
	start := make(chan struct{})
	errs := make(chan error, races)
	var saves sync.WaitGroup
	for i := range races {
		race, rate := quickRace(placed(ann, 1), placed(ben, 2)), tenPointsFrom(ben, ann)
		if i%2 == 1 {
			race, rate = quickRace(placed(ben, 1), placed(ann, 2)), tenPointsFrom(ann, ben)
		}
		saves.Go(func() {
			<-start
			errs <- s.SaveRace(t.Context(), race, rate)
		})
	}
	close(start)
	saves.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("SaveRace: %v", err)
		}
	}

	for _, p := range []store.Player{ann, ben} {
		var now, changes float64
		err := pool.QueryRow(t.Context(), `
			SELECT race_rating, (SELECT sum(rating_after - rating_before) FROM race_participants WHERE player_id = players.id)
			FROM players WHERE id = $1`, p.ID).Scan(&now, &changes)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(1000+changes-now) > 1e-6 {
			t.Errorf("%s is at %.4f, but their races add up to %.4f: a change was lost", p.Nickname, now, 1000+changes)
		}
		wantRating(t, pool, p, now, races, races/2)
	}
}

func TestFailedSaveChangesNoRating(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	rate := tenPointsFrom(ben, ann)
	race := quickRace(placed(ann, 1), placed(ben, 2))
	saveRatedRace(t, s, race, rate)
	if err := s.SaveRace(t.Context(), race, rate); err == nil {
		t.Error("saving a race twice worked, want an error")
	}
	wantRating(t, pool, ann, 1010, 1, 1)
	wantRating(t, pool, ben, 990, 1, 0)

	broken := quickRace(placed(ann, 1), placed(ben, 1))
	if err := s.SaveRace(t.Context(), broken, rate); err == nil {
		t.Error("two first places were saved, want an error")
	}
	wantRating(t, pool, ann, 1010, 1, 1)
}

func TestARaceWaitsForABan(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), "UPDATE players SET banned_at = now() WHERE id = $1", ben.ID); err != nil {
		t.Fatal(err)
	}
	var rated map[uuid.UUID]float64
	saved := make(chan error, 1)
	go func() {
		saved <- s.SaveRace(t.Context(), quickRace(placed(ann, 1), placed(ben, 2)), func(current map[uuid.UUID]float64) []store.NewRating {
			rated = current
			return nil
		})
	}()
	time.Sleep(300 * time.Millisecond)
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := <-saved; err != nil {
		t.Fatalf("SaveRace: %v", err)
	}
	if _, found := rated[ben.ID]; found || len(rated) != 1 {
		t.Errorf("ratings to change %v, want only Ann's: Ben was banned first", rated)
	}
}

func TestGuestsCantHaveARating(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	guest := newPlayer(t, s)
	for _, change := range []string{"race_rating = 1016", "rated_races = 1", "rated_races = 1, race_wins = 1"} {
		if _, err := pool.Exec(t.Context(), "UPDATE players SET "+change+" WHERE id = $1", guest.ID); err == nil {
			t.Errorf("a guest was given %s, want it refused", change)
		}
	}
}

func racer(t *testing.T, s *store.Store, pool *pgxpool.Pool, name string, current float64, races, wins int) store.Player {
	t.Helper()
	p := signedUp(t, s, "uid-"+name, name)
	exec(t, pool, "UPDATE players SET race_rating = $2, rated_races = $3, race_wins = $4 WHERE id = $1", p.ID, current, races, wins)
	return p
}

func raceLeaderboard(t *testing.T, s *store.Store, offset, limit int) []store.RaceEntry {
	t.Helper()
	entries, err := s.RaceLeaderboard(t.Context(), offset, limit)
	if err != nil {
		t.Fatalf("RaceLeaderboard: %v", err)
	}
	return entries
}

func wantRaceRows(t *testing.T, s *store.Store, offset, limit int, want ...string) {
	t.Helper()
	entries := raceLeaderboard(t, s, offset, limit)
	got := make([]string, len(entries))
	for i, e := range entries {
		got[i] = fmt.Sprintf("#%d %s %g %d/%d", e.Rank, e.Name, e.Rating, e.Wins, e.Races)
	}
	if !slices.Equal(got, want) {
		t.Errorf("race leaderboard from %d, at most %d: %q, want %q", offset, limit, got, want)
	}
}

func wantRaceRank(t *testing.T, s *store.Store, name string, want int) {
	t.Helper()
	got := 0
	if rank := profile(t, s, name).Race.Rank; rank != nil {
		got = *rank
	}
	if got != want {
		t.Errorf("%s's profile says place %d, want %d (0 is none)", name, got, want)
	}
}

func TestRaceLeaderboard(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	racer(t, s, pool, "Ann", 1100.5, 12, 3)
	racer(t, s, pool, "Bob", 1100.5, 30, 4)
	racer(t, s, pool, "Cat", 1100.75, 10, 0)
	racer(t, s, pool, "Dan", 870, 40, 9)

	wantRaceRows(t, s, 0, 10, "#1 Cat 1100.75 0/10", "#2 Bob 1100.5 4/30", "#3 Ann 1100.5 3/12", "#4 Dan 870 9/40")
	wantRaceRows(t, s, 0, 2, "#1 Cat 1100.75 0/10", "#2 Bob 1100.5 4/30")
	wantRaceRows(t, s, 2, 2, "#3 Ann 1100.5 3/12", "#4 Dan 870 9/40")
	wantRaceRows(t, s, 4, 2)
	for i, name := range []string{"Cat", "Bob", "Ann", "Dan"} {
		wantRaceRank(t, s, name, i+1)
	}
}

func TestRaceLeaderboardTiesGoToMoreWins(t *testing.T) {
	t.Parallel()
	s, pool, earlier, later := twoAccounts(t)
	if slices.Compare(earlier.ID[:], later.ID[:]) > 0 {
		earlier, later = later, earlier
	}
	exec(t, pool, "UPDATE players SET rated_races = 10")
	exec(t, pool, "UPDATE players SET race_wins = 1 WHERE id = $1", later.ID)

	wantRaceRows(t, s, 0, 10, "#1 "+later.Nickname+" 1000 1/10", "#2 "+earlier.Nickname+" 1000 0/10")
	wantRaceRank(t, s, later.Nickname, 1)
	wantRaceRank(t, s, earlier.Nickname, 2)
}

func TestRaceLeaderboardFullTies(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	names := map[uuid.UUID]string{}
	var ids []uuid.UUID
	for _, name := range []string{"Ann", "Bob", "Cat", "Dan"} {
		p := racer(t, s, pool, name, 1000, 10, 5)
		names[p.ID] = name
		ids = append(ids, p.ID)
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	for i, id := range ids {
		wantRaceRows(t, s, i, 1, fmt.Sprintf("#%d %s 1000 5/10", i+1, names[id]))
		wantRaceRank(t, s, names[id], i+1)
	}
}

func TestRaceLeaderboardNeedsTenRaces(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	for _, p := range []store.Player{ann, ben} {
		exec(t, pool, "UPDATE players SET rated_races = 8 WHERE id = $1", p.ID)
	}
	saveRatedRace(t, s, quickRace(placed(ann, 1), placed(ben, 2)), tenPointsFrom(ben, ann))
	wantRaceRows(t, s, 0, 10)
	wantRaceRank(t, s, "Ann", 0)
	if got := profile(t, s, "Ann").Race; got.Races != 9 || got.Wins != 1 || got.Rating != 1010 {
		t.Errorf("after 9 races: %+v, want 9 races, 1 win, rating 1010", got)
	}

	saveRatedRace(t, s, quickRace(placed(ann, 1), leaver(ben)), tenPointsFrom(ben, ann))
	if entries := raceLeaderboard(t, s, 0, 10); len(entries) != 2 || entries[0].Name != "Ann" || entries[0].Races != 10 {
		t.Errorf("after 10 races: %+v, want Ann, then Ben", entries)
	}
	wantRaceRank(t, s, "Ann", 1)
	wantRaceRank(t, s, "Ben", 2)
}

func TestRaceLeaderboardSkipsHiddenAndBanned(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	racer(t, s, pool, "Ann", 1300, 20, 9)
	hidden := racer(t, s, pool, "Bob", 1200, 20, 8)
	racer(t, s, pool, "Cat", 1100, 20, 7)
	setHidden(t, s, hidden.ID, true)
	ban(t, s, "Ann", raceStart)

	wantRaceRows(t, s, 0, 10, "#1 Cat 1100 7/20")
	wantRaceRank(t, s, "Cat", 1)
	wantRaceRank(t, s, "Bob", 0)
	if got := profile(t, s, "Bob").Race; got.Rating != 1200 || got.Races != 20 || got.Wins != 8 {
		t.Errorf("a hidden account's record %+v, want 1200 over 20 races with 8 wins", got)
	}

	setHidden(t, s, hidden.ID, false)
	wantRaceRows(t, s, 0, 10, "#1 Bob 1200 8/20", "#2 Cat 1100 7/20")
}

func TestAverageWPMCountsCleanQuickRaces(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	at := func(p store.NewRaceParticipant, wpm float64) store.NewRaceParticipant {
		p.Stats.WPM = wpm
		return p
	}
	exec(t, pool, "UPDATE players SET rated_races = 10 WHERE kind = 'user'")
	saveRace(t, s, newRace(at(placed(ann, 1), 200), placed(ben, 2)))
	saveTest(t, s, ann.ID, "time", 60, 210, 0.97)
	saveRace(t, s, quickRace(scripted(at(placed(ann, 1), 220)), placed(ben, 2)))
	removed := quickRace(at(placed(ann, 1), 230), leaver(ben))
	saveRace(t, s, removed)
	exec(t, pool, "UPDATE results SET removed_at = now() WHERE race_id = $1", removed.ID)

	average := func(name string) any {
		t.Helper()
		for _, e := range raceLeaderboard(t, s, 0, 10) {
			if e.Name == name {
				return show(e.AverageWPM)
			}
		}
		t.Fatalf("%s isn't on the race leaderboard", name)
		return nil
	}
	if got := average("Ann"); got != show[float64](nil) {
		t.Errorf("Ann's average with no clean quick race is %v, want none", got)
	}

	saveRace(t, s, quickRace(at(placed(ann, 1), 70), leaver(ben)))
	saveRace(t, s, quickRace(at(placed(ann, 1), 85), leaver(ben)))
	saveRace(t, s, quickRace(leaver(ann), at(placed(ben, 1), 90)))
	if got := average("Ann"); got != 77.5 {
		t.Errorf("Ann's average is %v, want 77.5", got)
	}
	if got := average("Ben"); got != 75.0 {
		t.Errorf("Ben's average is %v, want 75: 60 and 90", got)
	}
}
