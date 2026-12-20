package api_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func newPlacedAccount(t *testing.T, srv *httptest.Server, st *store.Store, token, username string) (*http.Client, uuid.UUID) {
	t.Helper()
	client := newAccount(t, srv, token, username)
	id := me(t, srv, client).ID
	savedTest(t, st, id, "solo", 0, 50, store.MinTypingMs)
	return client, id
}

func leaderboard(t *testing.T, srv *httptest.Server, path string) apigen.Leaderboard {
	t.Helper()
	res := do(t, srv, http.MethodGet, "/v1/leaderboards/"+path, nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/leaderboards/%s: status %d, want 200", path, res.StatusCode)
	}
	return decode[apigen.Leaderboard](t, res)
}

func wantRows(t *testing.T, srv *httptest.Server, path string, want ...string) {
	t.Helper()
	list := leaderboard(t, srv, path)
	got := make([]string, len(list.Entries))
	for i, e := range list.Entries {
		got[i] = fmt.Sprintf("#%d %s %g", e.Rank, e.Name, e.Wpm)
	}
	if list.Entries == nil || list.HasMore || !slices.Equal(got, want) {
		t.Errorf("%s: %q, more %v, null %v; want %q and no more", path, got, list.HasMore, list.Entries == nil, want)
	}
}

func TestGetLeaderboard(t *testing.T) {
	t.Parallel()
	manila, err := time.LoadLocation("Asia/Manila")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	year, month, day := now.In(manila).Date()
	midnight := time.Date(year, month, day, 0, 0, 0, 0, manila)
	cfg := withAccounts(newFakeAccounts("ann", "bob"))
	cfg.Now = func() time.Time { return now }
	srv, st, pool := newTestAPI(t, cfg)
	seedText(t, st)
	_, ann := newPlacedAccount(t, srv, st, "ann", "Ann")
	_, bob := newPlacedAccount(t, srv, st, "bob", "Bob")
	today := savedTest(t, st, ann, "time", 60, 80, 60_000)
	yesterday := savedTest(t, st, bob, "time", 60, 90, 60_000)
	for id, at := range map[uuid.UUID]time.Time{today.ID: midnight, yesterday.ID: midnight.Add(-time.Millisecond)} {
		if _, err := pool.Exec(t.Context(), "UPDATE results SET created_at = $2, raw_wpm = wpm + 5, consistency = 81.5 WHERE id = $1", id, at); err != nil {
			t.Fatal(err)
		}
	}

	wantRows(t, srv, "time/60", "#1 Bob 90", "#2 Ann 80")
	wantRows(t, srv, "time/60?period=all&page=1", "#1 Bob 90", "#2 Ann 80")
	wantRows(t, srv, "time/60?period=today", "#1 Ann 80")
	wantRows(t, srv, "time/60?page=2")
	wantRows(t, srv, "time/60?page=100")
	wantRows(t, srv, "words/10")

	row := leaderboard(t, srv, "time/60?period=today").Entries[0]
	if row.RawWpm != 85 || row.Accuracy != 0.97 || row.Consistency != 81.5 || !row.CreatedAt.Equal(midnight) {
		t.Errorf("row %+v, want raw 85, accuracy 0.97, consistency 81.5, made at %v", row, midnight)
	}
	body, err := io.ReadAll(do(t, srv, http.MethodGet, "/v1/leaderboards/time/60", nil, nil).Body)
	if err != nil {
		t.Fatal(err)
	}
	if text := strings.ToLower(string(body)); strings.Contains(text, "cheat") || strings.Contains(text, ann.String()) {
		t.Errorf("%s, want no cheat check and no player ID", body)
	}

	for _, path := range []string{"time/45", "words/15", "solo/60", "race/0", "time/abc", "time/60?page=0", "time/60?page=101", "time/60?page=x", "time/60?period=week"} {
		wantError(t, do(t, srv, http.MethodGet, "/v1/leaderboards/"+path, nil, nil), http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)
	}
}

func TestLeaderboardHasMore(t *testing.T) {
	t.Parallel()
	srv, _, pool := newTestAPI(t, testConfig)
	addAccounts := func(from, to int) {
		t.Helper()
		_, err := pool.Exec(t.Context(), `
			WITH added AS (
				INSERT INTO players (nickname, kind, firebase_uid, signed_up_at)
				SELECT 'racer' || n, 'user', 'uid-' || n, now() FROM generate_series($1::int, $2::int) AS n
				RETURNING id, nickname
			)
			INSERT INTO results (player_id, mode, test_length, rules_version, wpm, raw_wpm, accuracy, duration_ms, consistency, cheat_check)
			SELECT id, 'time', 60, 1, 200 - substr(nickname, 6)::int, 200, 1, $3, 90, 'passed' FROM added`, from, to, store.MinTypingMs)
		if err != nil {
			t.Fatal(err)
		}
	}

	addAccounts(1, 50)
	if list := leaderboard(t, srv, "time/60"); len(list.Entries) != 50 || list.HasMore {
		t.Errorf("50 accounts: %d rows, more %v; want 50 and no more", len(list.Entries), list.HasMore)
	}
	addAccounts(51, 51)
	if list := leaderboard(t, srv, "time/60"); len(list.Entries) != 50 || !list.HasMore || list.Entries[49].Rank != 50 {
		t.Errorf("51 accounts: %d rows, more %v; want 50 and more", len(list.Entries), list.HasMore)
	}
	wantRows(t, srv, "time/60?page=2", "#51 racer51 149")
}

func TestHideFromLeaderboards(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	seedText(t, st)
	ann, id := newPlacedAccount(t, srv, st, "ann", "Ann")
	savedTest(t, st, id, "time", 60, 80, 60_000)
	set := func(hidden bool) {
		t.Helper()
		res := renameAs(t, srv, ann, fmt.Sprintf(`{"hiddenFromLeaderboards":%v}`, hidden))
		if res.StatusCode != http.StatusOK {
			t.Fatalf("hidden %v: status %d, want 200", hidden, res.StatusCode)
		}
		if got := decode[apigen.Player](t, res); got.HiddenFromLeaderboards != hidden || got.Nickname != "Ann" {
			t.Errorf("after hidden %v: %+v", hidden, got)
		}
		if got := me(t, srv, ann); got.HiddenFromLeaderboards != hidden {
			t.Errorf("GET /v1/me says hidden %v, want %v", got.HiddenFromLeaderboards, hidden)
		}
	}
	places := func() int {
		t.Helper()
		p := decode[apigen.Profile](t, profileOf(t, srv, "Ann"))
		if p.Places == nil || len(p.Best) != 1 {
			t.Errorf("places %v and %d best results, want a list, and the best result always shown", p.Places, len(p.Best))
		}
		return len(p.Places)
	}

	if me(t, srv, ann).HiddenFromLeaderboards || places() != 1 {
		t.Error("a new account is hidden, want it shown")
	}
	set(true)
	wantRows(t, srv, "time/60")
	if n := places(); n != 0 {
		t.Errorf("a hidden account has %d places, want 0", n)
	}
	set(false)
	wantRows(t, srv, "time/60", "#1 Ann 80")
	if n := places(); n != 1 {
		t.Errorf("shown again: %d places, want 1", n)
	}

	guest := newGuest(t, srv)
	before := me(t, srv, guest).Nickname
	for _, body := range []string{`{"hiddenFromLeaderboards":true}`, `{"hiddenFromLeaderboards":false}`, `{"nickname":"Sneaky_1","hiddenFromLeaderboards":true}`} {
		wantError(t, renameAs(t, srv, guest, body), http.StatusForbidden, apigen.ErrorCodeNotAnAccount)
	}
	if got := me(t, srv, guest); got.Nickname != before || got.HiddenFromLeaderboards {
		t.Errorf("after the refusals the guest is %+v, want nothing changed", got)
	}
}

func TestProfilePlaces(t *testing.T) {
	t.Parallel()
	srv, st, pool := newTestAPI(t, withAccounts(newFakeAccounts("ann", "bob")))
	seedText(t, st)
	_, ann := newPlacedAccount(t, srv, st, "ann", "Ann")
	_, bob := newPlacedAccount(t, srv, st, "bob", "Bob")
	savedTest(t, st, ann, "time", 60, 80, 60_000)
	savedTest(t, st, bob, "time", 60, 90, 60_000)
	savedTest(t, st, ann, "words", 10, 95, 7_600)
	failed := savedTest(t, st, ann, "time", 15, 200, 15_000)
	if _, err := pool.Exec(t.Context(), "UPDATE results SET cheat_check = 'too_even' WHERE id = $1", failed.ID); err != nil {
		t.Fatal(err)
	}

	got := decode[apigen.Profile](t, profileOf(t, srv, "ann"))
	want := []apigen.Place{{Mode: apigen.WordModeTime, Length: 60, Rank: 2}, {Mode: apigen.WordModeWords, Length: 10, Rank: 1}}
	if !slices.Equal(got.Places, want) {
		t.Errorf("places %+v, want %+v", got.Places, want)
	}
	if len(got.Best) != 3 {
		t.Errorf("%d best results, want 3: the profile still shows the failed one", len(got.Best))
	}
}
