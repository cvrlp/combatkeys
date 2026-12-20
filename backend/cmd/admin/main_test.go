package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

type output struct {
	code           int
	stdout, stderr string
}

func runWith(t *testing.T, env map[string]string, args ...string) output {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(t.Context(), args, func(key string) string { return env[key] }, &stdout, &stderr)
	return output{code, stdout.String(), stderr.String()}
}

func wantUsageError(t *testing.T, args ...string) {
	t.Helper()
	got := runWith(t, nil, args...)
	if got.code != 2 || got.stdout != "" || !strings.Contains(got.stderr, "ban NAME") {
		t.Errorf("admin %q = %+v, want exit 2 and the usage on stderr", args, got)
	}
}

func TestNoArgumentsPrintsUsage(t *testing.T) {
	t.Parallel()
	wantUsageError(t)
}

func TestUnknownCommand(t *testing.T) {
	t.Parallel()
	wantUsageError(t, "promote", "Ann")
}

func TestBadResultID(t *testing.T) {
	t.Parallel()
	wantUsageError(t, "remove-result", "12")
	wantUsageError(t, "restore-result", "")
}

func TestWrongArguments(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"ban"}, {"ban", "Ann", "Bob"}, {"unban"}, {"clear-details"}, {"remove-result"}, {"rescore", "now"},
		{"recent", "many"}, {"recent", "0"}, {"recent", "-1"}, {"recent", "1001"}, {"recent", "5", "5"},
	} {
		wantUsageError(t, args...)
	}
}

func TestMissingSettings(t *testing.T) {
	t.Parallel()
	if got := runWith(t, nil, "recent"); got.code != 1 || !strings.Contains(got.stderr, "DATABASE_URL is not set") {
		t.Errorf("recent with no settings = %+v, want exit 1 about DATABASE_URL", got)
	}
	env := map[string]string{"DATABASE_URL": "postgres://db"}
	for _, command := range []string{"ban", "unban"} {
		if got := runWith(t, env, command, "Ann"); got.code != 1 || !strings.Contains(got.stderr, "FIREBASE_PROJECT_ID is not set") {
			t.Errorf("%s with no Firebase settings = %+v, want exit 1 about FIREBASE_PROJECT_ID", command, got)
		}
	}
}

func newAccount(t *testing.T, st *store.Store, name string) store.Player {
	t.Helper()
	_, guestHash := player.NewSessionToken()
	_, hash := player.NewSessionToken()
	expires := time.Now().Add(time.Hour)
	p, err := st.CreateGuest(t.Context(), name, guestHash, expires)
	if err != nil {
		t.Fatal(err)
	}
	p, err = st.CreateAccount(t.Context(), p.ID, store.NewAccount{FirebaseUID: "uid-" + name, Username: name, TokenHash: hash, ExpiresAt: expires, SignedUpAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestResultCommands(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	env := map[string]string{"DATABASE_URL": pool.Config().ConnString()}
	keys := []engine.Keystroke{{Key: "a", T: 0}}
	for i := range 59 {
		keys = append(keys, engine.Keystroke{Key: "a", T: keys[i].T + 100})
	}
	res, _, err := st.SaveResult(t.Context(), store.NewResult{
		PlayerID:       newAccount(t, st, "Ann").ID,
		Mode:           "words",
		TestLength:     new(25),
		Words:          []string{"that", "river"},
		IdempotencyKey: "one",
		RulesVersion:   engine.WordsRulesVersion,
		Stats:          engine.Stats{DurationMs: 5900, WPM: 81.26, RawWPM: 90, Accuracy: 0.9726, Progress: 1},
		Events:         keys,
	})
	if err != nil {
		t.Fatal(err)
	}
	id := res.ID.String()
	if _, err := pool.Exec(t.Context(), "UPDATE results SET consistency = NULL, cheat_check = NULL, created_at = '2026-12-20 12:34:56+00'"); err != nil {
		t.Fatal(err)
	}
	made := time.Date(2026, 12, 20, 12, 34, 56, 0, time.UTC).Local().Format("2006-01-02 15:04")

	row := func(want ...string) {
		t.Helper()
		got := runWith(t, env, "recent")
		lines := strings.Split(strings.TrimSpace(got.stdout), "\n")
		if got.code != 0 || got.stderr != "" || len(lines) != 2 {
			t.Fatalf("recent = %+v, want a heading and one row", got)
		}
		if row := strings.Join(strings.Fields(lines[1]), " "); row != strings.Join(want, " ") {
			t.Errorf("recent shows %q, want %q", row, strings.Join(want, " "))
		}
	}
	succeeds := func(want string, args ...string) {
		t.Helper()
		if got := runWith(t, env, args...); got != (output{stdout: want + "\n"}) {
			t.Errorf("admin %q = %+v, want exit 0 saying %q", args, got, want)
		}
	}

	row(id, made, "Ann", "words", "25", "81.3", "97.3%", "-", "unchecked", "no")
	succeeds("results checked: 1", "rescore")
	row(id, made, "Ann", "words", "25", "81.3", "97.3%", "100.0%", "too_even", "no")
	succeeds("removed "+id+" from the leaderboards", "remove-result", id)
	row(id, made, "Ann", "words", "25", "81.3", "97.3%", "100.0%", "too_even", "yes")
	succeeds("put "+id+" back on the leaderboards", "restore-result", id)
	row(id, made, "Ann", "words", "25", "81.3", "97.3%", "100.0%", "too_even", "no")
	succeeds("cleared the bio and links of Ann", "clear-details", "Ann")

	unknown := uuid.NewString()
	if got := runWith(t, env, "remove-result", unknown); got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, unknown) {
		t.Errorf("removing an unknown result = %+v, want exit 1 naming it", got)
	}
}

func TestBanCommands(t *testing.T) {
	answer := `{"error": {"code": 400, "message": "USER_NOT_FOUND"}}`
	firebase := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, answer)
	}))
	defer firebase.Close()
	host := strings.TrimPrefix(firebase.URL, "http://")
	t.Setenv("FIREBASE_AUTH_EMULATOR_HOST", host)
	pool := storetest.NewDB(t)
	st := store.New(pool)
	newAccount(t, st, "Ann")
	env := map[string]string{"DATABASE_URL": pool.Config().ConnString(), "FIREBASE_PROJECT_ID": "demo-combatkeys", "FIREBASE_AUTH_EMULATOR_HOST": host}
	wantBanned := func(want bool) {
		t.Helper()
		p, err := st.AccountByFirebaseUID(t.Context(), "uid-Ann")
		if err != nil || (p.BannedAt != nil) != want {
			t.Errorf("Ann is banned at %v, %v; want banned %v", p.BannedAt, err, want)
		}
	}

	got := runWith(t, env, "ban", "Ann")
	if got.code != 0 || got.stdout != "banned Ann\n" || !strings.Contains(got.stderr, "Firebase has no user for Ann") {
		t.Errorf("ban = %+v, want exit 0 with a note about the missing Firebase user", got)
	}
	wantBanned(true)
	got = runWith(t, env, "unban", "Ann")
	if got.code != 0 || got.stdout != "unbanned Ann\n" || !strings.Contains(got.stderr, "Firebase has no user for Ann") {
		t.Errorf("unban = %+v, want exit 0 with a note about the missing Firebase user", got)
	}
	wantBanned(false)

	answer = `{"error": {"code": 400, "message": "PERMISSION_DENIED"}}`
	got = runWith(t, env, "ban", "Ann")
	if got.code != 1 || got.stdout != "" || !strings.Contains(got.stderr, "run the same command again") {
		t.Errorf("ban while Firebase refuses = %+v, want exit 1 saying to run it again", got)
	}
	wantBanned(true)

	got = runWith(t, env, "ban", "nobody")
	if got.code != 1 || !strings.Contains(got.stderr, `no account is named "nobody"`) {
		t.Errorf("ban nobody = %+v, want exit 1 saying there's no such account", got)
	}
}
