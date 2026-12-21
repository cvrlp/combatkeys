package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

type output struct {
	code           int
	stdout, stderr string
}

func runIn(t *testing.T, pool *pgxpool.Pool, projectID string, args ...string) output {
	t.Helper()
	env := map[string]string{"DATABASE_URL": pool.Config().ConnString(), "FIREBASE_PROJECT_ID": projectID}
	var stdout, stderr bytes.Buffer
	code := run(t.Context(), args, func(key string) string { return env[key] }, &stdout, &stderr)
	return output{code, stdout.String(), stderr.String()}
}

func newAccounts(t *testing.T, names ...string) (*store.Store, *pgxpool.Pool) {
	t.Helper()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	texts, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SyncTexts(t.Context(), texts); err != nil {
		t.Fatal(err)
	}
	expires := time.Now().Add(time.Hour)
	for _, name := range names {
		_, guestHash := player.NewSessionToken()
		_, hash := player.NewSessionToken()
		guest, err := st.CreateGuest(t.Context(), name, guestHash, expires)
		if err != nil {
			t.Fatal(err)
		}
		_, err = st.CreateAccount(t.Context(), guest.ID, store.NewAccount{FirebaseUID: "uid-" + name, Username: name, TokenHash: hash, ExpiresAt: expires, SignedUpAt: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
	}
	return st, pool
}

func wantRecord(t *testing.T, st *store.Store, name string, races, wins int) store.RaceRecord {
	t.Helper()
	profile, err := st.Profile(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	if got := profile.Race; got.Races != races || got.Wins != wins {
		t.Errorf("%s has %d rated races and %d wins, want %d and %d", name, got.Races, got.Wins, races, wins)
	}
	return profile.Race
}

func TestRefusesARealProject(t *testing.T) {
	t.Parallel()
	st, pool := newAccounts(t, "Ann", "Ben")
	for _, projectID := range []string{"combatkeys", ""} {
		got := runIn(t, pool, projectID, "Ann", "Ben")
		if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "FIREBASE_PROJECT_ID must start with demo-") {
			t.Errorf("project %q: %+v, want exit 1 about the project", projectID, got)
		}
	}
	wantRecord(t, st, "Ann", 0, 0)
}

func TestSavesRaces(t *testing.T) {
	t.Parallel()
	st, pool := newAccounts(t, "Ann", "Ben", "Cat")
	if got := runIn(t, pool, "demo-combatkeys", "-races", "3", "Ann", "ben", "Cat"); got != (output{stdout: "saved 3 races\n"}) {
		t.Errorf("testraces = %+v, want exit 0 and 3 races", got)
	}
	ann := wantRecord(t, st, "Ann", 3, 3)
	ben := wantRecord(t, st, "Ben", 3, 0)
	cat := wantRecord(t, st, "Cat", 3, 0)
	if ann.Rating <= ben.Rating || ben.Rating <= cat.Rating {
		t.Errorf("ratings %v, %v, %v; want them in finishing order", ann.Rating, ben.Rating, cat.Rating)
	}
}

func TestRatesEveryoneInABigRace(t *testing.T) {
	t.Parallel()
	names := []string{"Ann", "Ben", "Cat", "Dan", "Eve", "Fay", "Gus", "Hal", "Ivy", "Jon"}
	st, pool := newAccounts(t, names...)
	if got := runIn(t, pool, "demo-combatkeys", append([]string{"-races", "1"}, names...)...); got.code != 0 {
		t.Fatalf("testraces = %+v, want exit 0", got)
	}
	for i, name := range names {
		wins := 0
		if i == 0 {
			wins = 1
		}
		wantRecord(t, st, name, 1, wins)
	}
}

func TestSavesTenRacesUnlessToldOtherwise(t *testing.T) {
	t.Parallel()
	st, pool := newAccounts(t, "Ann", "Ben")
	if got := runIn(t, pool, "demo-combatkeys", "Ann", "Ben"); got.code != 0 {
		t.Fatalf("testraces = %+v, want exit 0", got)
	}
	if ann := wantRecord(t, st, "Ann", 10, 10); ann.Rank == nil || *ann.Rank != 1 {
		t.Errorf("Ann's place is %v, want 1", ann.Rank)
	}
	entries, err := st.RaceLeaderboard(t.Context(), 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.AverageWPM == nil || *e.AverageWPM < 20 || *e.AverageWPM > 150 {
			t.Errorf("%s averages %v wpm, want a person's speed", e.Name, e.AverageWPM)
		}
	}
}

func TestWrongArguments(t *testing.T) {
	t.Parallel()
	_, pool := newAccounts(t, "Ann", "Ben")
	for _, args := range [][]string{{}, {"Ann"}, {"-races", "0", "Ann", "Ben"}, {"-races", "many", "Ann", "Ben"}} {
		if got := runIn(t, pool, "demo-combatkeys", args...); got.code != 2 || got.stdout != "" || !strings.Contains(got.stderr, "usage: testraces") {
			t.Errorf("testraces %q = %+v, want exit 2 and the usage", args, got)
		}
	}
	got := runIn(t, pool, "demo-combatkeys", "Ann", "nobody")
	if got.code != 1 || !strings.Contains(got.stderr, `no account is named "nobody"`) {
		t.Errorf("an unknown name = %+v, want exit 1 naming it", got)
	}
	if got := runIn(t, pool, "demo-combatkeys", "Ann", "ann"); got.code != 1 || !strings.Contains(got.stderr, "twice") {
		t.Errorf("the same name twice = %+v, want exit 1", got)
	}
}
