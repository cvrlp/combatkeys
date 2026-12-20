package store_test

import (
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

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
	p.Events = keysWithGaps(evenGaps)
	return p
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

func TestQuickRaceRatesAccounts(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	first := quickRace(placed(ann, 1), placed(ben, 2))
	saveRace(t, s, first)
	wantRating(t, pool, ann, 1016, 1, 1)
	wantRating(t, pool, ben, 984, 1, 0)
	wantChange(t, pool, first, ann, "1000 to 1016")
	wantChange(t, pool, first, ben, "1000 to 984")

	second := quickRace(placed(ben, 1), placed(ann, 2))
	saveRace(t, s, second)
	wantRating(t, pool, ann, 998.53, 2, 1)
	wantRating(t, pool, ben, 1001.47, 2, 1)
	wantChange(t, pool, second, ann, "1016 to 999")
}

func TestPrivateRaceIsntRated(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	race := newRace(placed(ann, 1), placed(ben, 2))
	saveRace(t, s, race)
	for _, p := range []store.Player{ann, ben} {
		wantRating(t, pool, p, 1000, 0, 0)
		wantChange(t, pool, race, p, "unrated")
	}
}

func TestRaceAgainstGhostsAndGuestsIsntRated(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	guest := newPlayer(t, s)
	race := quickRace(placed(ann, 1), placed(guest, 2), ghost(record(t, s, ben, textA, 60), 3, 40_000))
	saveRace(t, s, race)
	for _, p := range []store.Player{ann, ben, guest} {
		wantRating(t, pool, p, 1000, 0, 0)
	}
	wantChange(t, pool, race, ann, "unrated")
}

func TestGhostFirstMeansNoWin(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	saveRace(t, s, quickRace(ghost(record(t, s, ben, textA, 90), 1, 20_000), placed(ann, 2), placed(ben, 3)))
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)
}

func TestGuestFirstMeansNoWin(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	guest := newPlayer(t, s)
	race := quickRace(placed(guest, 1), placed(ann, 2), placed(ben, 3))
	saveRace(t, s, race)
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)
	wantRating(t, pool, guest, 1000, 0, 0)
	wantChange(t, pool, race, guest, "unrated")
}

func TestLeavingCosts(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	race := quickRace(placed(ann, 1), leaver(ben))
	saveRace(t, s, race)
	wantRating(t, pool, ann, 1016, 1, 1)
	wantRating(t, pool, ben, 984, 1, 0)
	wantChange(t, pool, race, ben, "1000 to 984")
}

func TestFailedCheatCheckIsLeftOut(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	cheat := signedUp(t, s, "uid-cheat", "Cheat")

	race := quickRace(scripted(placed(cheat, 1)), placed(ann, 2), placed(ben, 3))
	saveRace(t, s, race)
	wantRating(t, pool, cheat, 1000, 0, 0)
	wantChange(t, pool, race, cheat, "unrated")
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)

	alone := quickRace(placed(ann, 1), scripted(placed(cheat, 2)))
	saveRace(t, s, alone)
	wantRating(t, pool, ann, 1016, 1, 0)
	wantChange(t, pool, alone, ann, "unrated")
}

func TestBannedAndDeletedAreLeftOut(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	banned, deleted := signedUp(t, s, "uid-banned", "Banned"), signedUp(t, s, "uid-deleted", "Deleted")
	ban(t, s, "Banned", raceStart)
	exec(t, pool, "DELETE FROM players WHERE id = $1", deleted.ID)

	saveRace(t, s, quickRace(placed(banned, 1), placed(deleted, 2), placed(ann, 3), placed(ben, 4)))
	wantRating(t, pool, banned, 1000, 0, 0)
	wantRating(t, pool, ann, 1016, 1, 0)
	wantRating(t, pool, ben, 984, 1, 0)

	saveRace(t, s, quickRace(placed(ann, 1), placed(banned, 2)))
	wantRating(t, pool, ann, 1016, 1, 0)
}

func TestGuestWhoSignedUpIsRated(t *testing.T) {
	t.Parallel()
	s, pool, ann, _ := twoAccounts(t)
	guest := newPlayer(t, s)
	race := quickRace(placed(guest, 1), placed(ann, 2))
	if _, err := s.CreateAccount(t.Context(), guest.ID, newAccount("uid-cat", "Cat")); err != nil {
		t.Fatal(err)
	}
	saveRace(t, s, race)
	wantRating(t, pool, guest, 1016, 1, 1)
	wantRating(t, pool, ann, 984, 1, 0)
}

func TestTwoRacesAtOnce(t *testing.T) {
	t.Parallel()
	s, pool, ann, ben := twoAccounts(t)
	const races = 20
	start := make(chan struct{})
	errs := make(chan error, races)
	var saves sync.WaitGroup
	for i := range races {
		race := quickRace(placed(ann, 1), placed(ben, 2))
		if i%2 == 1 {
			race = quickRace(placed(ben, 1), placed(ann, 2))
		}
		saves.Go(func() {
			<-start
			errs <- s.SaveRace(t.Context(), race)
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
	race := quickRace(placed(ann, 1), placed(ben, 2))
	saveRace(t, s, race)
	if err := s.SaveRace(t.Context(), race); err == nil {
		t.Error("saving a race twice worked, want an error")
	}
	wantRating(t, pool, ann, 1016, 1, 1)
	wantRating(t, pool, ben, 984, 1, 0)

	broken := quickRace(placed(ann, 1), placed(ben, 1))
	if err := s.SaveRace(t.Context(), broken); err == nil {
		t.Error("two first places were saved, want an error")
	}
	wantRating(t, pool, ann, 1016, 1, 1)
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
	saved := make(chan error, 1)
	go func() { saved <- s.SaveRace(t.Context(), quickRace(placed(ann, 1), placed(ben, 2))) }()
	time.Sleep(300 * time.Millisecond)
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := <-saved; err != nil {
		t.Fatalf("SaveRace: %v", err)
	}
	wantRating(t, pool, ann, 1000, 0, 0)
	wantRating(t, pool, ben, 1000, 0, 0)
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
