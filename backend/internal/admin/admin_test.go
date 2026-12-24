package admin_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/admin"
	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

var now = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

type fakeAccounts struct {
	calls []string
	fail  map[string]error
}

func (f *fakeAccounts) call(call string) error {
	f.calls = append(f.calls, call)
	err := f.fail[call]
	delete(f.fail, call)
	return err
}

func (f *fakeAccounts) SetDisabled(_ context.Context, uid string, disabled bool) error {
	return f.call(fmt.Sprintf("disabled=%t %s", disabled, uid))
}

func (f *fakeAccounts) RevokeSessions(_ context.Context, uid string) error {
	return f.call("revoke " + uid)
}

func (f *fakeAccounts) wantCalls(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(f.calls, want) {
		t.Errorf("Firebase calls %q, want %q", f.calls, want)
	}
	f.calls = nil
}

func newAdmin(t *testing.T) (*admin.Admin, *store.Store, *fakeAccounts) {
	t.Helper()
	st := store.New(storetest.NewDB(t))
	accounts := &fakeAccounts{fail: map[string]error{}}
	return admin.New(st, accounts, func() time.Time { return now }), st, accounts
}

func newGuest(t *testing.T, st *store.Store, name string) store.Player {
	t.Helper()
	_, hash := player.NewSessionToken()
	p, err := st.CreateGuest(t.Context(), name, hash, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func newAccount(t *testing.T, st *store.Store, name string) store.Player {
	t.Helper()
	_, hash := player.NewSessionToken()
	p, err := st.CreateAccount(t.Context(), newGuest(t, st, name).ID, store.NewAccount{
		FirebaseUID: "uid-" + name,
		Username:    name,
		TokenHash:   hash,
		ExpiresAt:   time.Now().Add(time.Hour),
		SignedUpAt:  time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func saveTest(t *testing.T, st *store.Store, playerID uuid.UUID, wpm float64, gaps ...int64) store.Result {
	t.Helper()
	keys := []engine.Keystroke{{Key: "a", T: 0}}
	for i := range 59 {
		keys = append(keys, engine.Keystroke{Key: "a", T: keys[i].T + gaps[i%len(gaps)]})
	}
	res, _, err := st.SaveResult(t.Context(), store.NewResult{
		PlayerID:       playerID,
		Mode:           "time",
		TestLength:     new(60),
		Words:          []string{"that", "river", "small"},
		IdempotencyKey: uuid.NewString(),
		RulesVersion:   engine.WordsRulesVersion,
		Stats:          engine.Stats{DurationMs: store.MinTypingMs, WPM: wpm, RawWPM: wpm, Accuracy: 0.97, Progress: 1},
		Events:         keys,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := results.New(st).Rescore(t.Context()); err != nil {
		t.Fatal(err)
	}
	return res
}

func wantList(t *testing.T, st *store.Store, want ...string) {
	t.Helper()
	entries, err := st.Leaderboard(t.Context(), store.LeaderboardQuery{Mode: "time", Length: 60, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, fmt.Sprintf("%s %g", e.Name, e.Result.Wpm))
	}
	if !slices.Equal(got, want) {
		t.Errorf("leaderboard %q, want %q", got, want)
	}
}

func wantBanned(t *testing.T, st *store.Store, uid string, want bool) {
	t.Helper()
	p, err := st.AccountByFirebaseUID(t.Context(), uid)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.BannedAt != nil; got != want {
		t.Errorf("%s is banned: %v, want %v", p.Nickname, got, want)
	}
	if want && !p.BannedAt.Equal(now) {
		t.Errorf("%s was banned at %v, want %v", p.Nickname, p.BannedAt, now)
	}
}

func TestBanDisablesAndRevokes(t *testing.T) {
	t.Parallel()
	a, st, accounts := newAdmin(t)
	newAccount(t, st, "Ann")
	newAccount(t, st, "Bob")

	if err := a.Ban(t.Context(), "ann"); err != nil {
		t.Fatalf("Ban: %v", err)
	}
	wantBanned(t, st, "uid-Ann", true)
	wantBanned(t, st, "uid-Bob", false)
	accounts.wantCalls(t, "disabled=true uid-Ann", "revoke uid-Ann")
}

func TestBanRetriesFirebase(t *testing.T) {
	t.Parallel()
	a, st, accounts := newAdmin(t)
	newAccount(t, st, "Ann")
	outage := errors.New("firebase is down")

	for _, failing := range []string{"disabled=true uid-Ann", "revoke uid-Ann"} {
		accounts.fail[failing] = outage
		if err := a.Ban(t.Context(), "Ann"); !errors.Is(err, outage) {
			t.Errorf("Ban while %q fails = %v, want the outage", failing, err)
		}
		wantBanned(t, st, "uid-Ann", true)
	}
	accounts.calls = nil
	if err := a.Ban(t.Context(), "Ann"); err != nil {
		t.Errorf("Ban again: %v", err)
	}
	accounts.wantCalls(t, "disabled=true uid-Ann", "revoke uid-Ann")
}

func TestBanWithoutAFirebaseUser(t *testing.T) {
	t.Parallel()
	a, st, accounts := newAdmin(t)
	newAccount(t, st, "Ann")

	accounts.fail["disabled=true uid-Ann"] = account.ErrNoUser
	if err := a.Ban(t.Context(), "Ann"); !errors.Is(err, account.ErrNoUser) {
		t.Errorf("Ban = %v, want ErrNoUser", err)
	}
	wantBanned(t, st, "uid-Ann", true)

	accounts.fail["disabled=false uid-Ann"] = account.ErrNoUser
	if err := a.Unban(t.Context(), "Ann"); !errors.Is(err, account.ErrNoUser) {
		t.Errorf("Unban = %v, want ErrNoUser", err)
	}
	wantBanned(t, st, "uid-Ann", false)
}

func TestUnbanEnables(t *testing.T) {
	t.Parallel()
	a, st, accounts := newAdmin(t)
	newAccount(t, st, "Ann")
	if err := a.Ban(t.Context(), "Ann"); err != nil {
		t.Fatal(err)
	}
	accounts.calls = nil

	if err := a.Unban(t.Context(), "ANN"); err != nil {
		t.Fatalf("Unban: %v", err)
	}
	wantBanned(t, st, "uid-Ann", false)
	accounts.wantCalls(t, "disabled=false uid-Ann")
}

func TestUnknownName(t *testing.T) {
	t.Parallel()
	a, st, accounts := newAdmin(t)
	guest := newGuest(t, st, "Guest")

	for name, act := range map[string]func(context.Context, string) error{"Ban": a.Ban, "Unban": a.Unban, "ClearDetails": a.ClearDetails} {
		for _, username := range []string{"nobody", guest.Nickname, "%", ""} {
			if err := act(t.Context(), username); !errors.Is(err, store.ErrNotFound) {
				t.Errorf("%s(%q) = %v, want ErrNotFound", name, username, err)
			}
		}
	}
	accounts.wantCalls(t)
}

func TestRemoveAndRestoreResult(t *testing.T) {
	t.Parallel()
	a, st, _ := newAdmin(t)
	ann, bob := newAccount(t, st, "Ann"), newAccount(t, st, "Bob")
	slower := saveTest(t, st, ann.ID, 80, 45, 80, 60, 120)
	best := saveTest(t, st, ann.ID, 100, 45, 80, 60, 120)
	saveTest(t, st, bob.ID, 90, 45, 80, 60, 120)
	wantList(t, st, "Ann 100", "Bob 90")

	if err := a.RemoveResult(t.Context(), best.ID); err != nil {
		t.Fatalf("RemoveResult: %v", err)
	}
	wantList(t, st, "Bob 90", "Ann 80")
	if err := a.RemoveResult(t.Context(), slower.ID); err != nil {
		t.Fatalf("RemoveResult: %v", err)
	}
	wantList(t, st, "Bob 90")

	if err := a.RestoreResult(t.Context(), best.ID); err != nil {
		t.Fatalf("RestoreResult: %v", err)
	}
	wantList(t, st, "Ann 100", "Bob 90")

	for name, act := range map[string]func(context.Context, uuid.UUID) error{"RemoveResult": a.RemoveResult, "RestoreResult": a.RestoreResult} {
		if err := act(t.Context(), uuid.New()); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("%s of an unknown result = %v, want ErrNotFound", name, err)
		}
	}
}

func TestClearDetails(t *testing.T) {
	t.Parallel()
	a, st, _ := newAdmin(t)
	details := store.Details{Bio: new("hello"), GitHub: new("ann"), X: new("ann"), Website: new("https://example.com")}
	for _, name := range []string{"Ann", "Bob"} {
		if err := st.SetDetails(t.Context(), newAccount(t, st, name).ID, details); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Ban(t.Context(), "Ann"); err != nil {
		t.Fatal(err)
	}

	if err := a.ClearDetails(t.Context(), "ann"); err != nil {
		t.Fatalf("ClearDetails of a banned account: %v", err)
	}
	if err := a.Unban(t.Context(), "Ann"); err != nil {
		t.Fatal(err)
	}
	anns, err := st.Profile(t.Context(), "Ann")
	if err != nil || anns.Details != (store.Details{}) {
		t.Errorf("Ann's details = %+v, %v; want none", anns.Details, err)
	}
	bobs, err := st.Profile(t.Context(), "Bob")
	if err != nil || bobs.Details.Bio == nil || bobs.Details.Website == nil {
		t.Errorf("Bob's details = %+v, %v; want them kept", bobs.Details, err)
	}
}

func TestRecentShowsVerdicts(t *testing.T) {
	t.Parallel()
	a, st, _ := newAdmin(t)
	ann, bob := newAccount(t, st, "Ann"), newAccount(t, st, "Bob")
	saveTest(t, st, ann.ID, 80, 45, 80, 60, 120)
	saveTest(t, st, ann.ID, 120, 100)
	removed := saveTest(t, st, bob.ID, 300, 5)
	saveTest(t, st, newGuest(t, st, "Guest").ID, 70, 45, 80, 60, 120)
	if err := a.RemoveResult(t.Context(), removed.ID); err != nil {
		t.Fatal(err)
	}

	recent := func(limit int) []string {
		t.Helper()
		entries, err := a.Recent(t.Context(), limit)
		if err != nil {
			t.Fatalf("Recent: %v", err)
		}
		var got []string
		for _, e := range entries {
			got = append(got, fmt.Sprintf("%s %g %s removed=%t", e.Name, e.Result.Wpm, *e.Result.CheatCheck, e.Result.RemovedAt != nil))
		}
		return got
	}
	want := []string{"Bob 300 too_fast removed=true", "Ann 120 too_even removed=false", "Ann 80 passed removed=false"}
	if got := recent(10); !slices.Equal(got, want) {
		t.Errorf("Recent(10) = %q, want %q", got, want)
	}
	if got := recent(2); !slices.Equal(got, want[:2]) {
		t.Errorf("Recent(2) = %q, want %q", got, want[:2])
	}
}

func TestRecentLeavesOutTextTests(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	a := admin.New(st, nil, time.Now)
	res := saveTest(t, st, newAccount(t, st, "Ann").ID, 80, 45, 80, 60, 120)
	texts, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SyncTexts(t.Context(), texts); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE results SET mode = 'solo', test_length = NULL, text_id = $2 WHERE id = $1", res.ID, texts[0].ID); err != nil {
		t.Fatal(err)
	}

	if got, err := a.Recent(t.Context(), 10); err != nil || len(got) != 0 {
		t.Errorf("Recent = %+v, %v; want nothing", got, err)
	}
}

func TestRescore(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	a := admin.New(st, nil, time.Now)
	saveTest(t, st, newAccount(t, st, "Ann").ID, 80, 45, 80, 60, 120)
	if _, err := pool.Exec(t.Context(), "UPDATE results SET consistency = NULL, cheat_check = NULL"); err != nil {
		t.Fatal(err)
	}
	wantList(t, st)

	for _, want := range []int{1, 0} {
		if n, err := a.Rescore(t.Context()); err != nil || n != want {
			t.Errorf("Rescore = %d, %v; want %d", n, err, want)
		}
	}
	wantList(t, st, "Ann 80")
}
