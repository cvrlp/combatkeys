package api_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func withBearer(token string) http.Header {
	header := http.Header{}
	if token != "" {
		header.Set("Authorization", "Bearer "+token)
	}
	return header
}

func signIn(t *testing.T, srv *httptest.Server, client *http.Client, token string) *http.Response {
	t.Helper()
	return doWith(t, client, http.MethodPost, srv.URL+"/v1/sign-in", withBearer(token), nil)
}

func signedInAs(t *testing.T, srv *httptest.Server, client *http.Client, token string) apigen.SignedIn {
	t.Helper()
	res := signIn(t, srv, client, token)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("sign in with %q: status %d, want 200", token, res.StatusCode)
	}
	return decode[apigen.SignedIn](t, res)
}

func settle(t *testing.T, srv *httptest.Server, client *http.Client, keep bool) *http.Response {
	t.Helper()
	body := strings.NewReader(fmt.Sprintf(`{"keep":%t}`, keep))
	return doWith(t, client, http.MethodPost, srv.URL+"/v1/me/guest-result", http.Header{"Content-Type": {"application/json"}}, body)
}

func signOutEverywhere(t *testing.T, srv *httptest.Server, client *http.Client, token string) *http.Response {
	t.Helper()
	return doWith(t, client, http.MethodPost, srv.URL+"/v1/me/sign-out-everywhere", withBearer(token), nil)
}

func me(t *testing.T, srv *httptest.Server, client *http.Client) apigen.Player {
	t.Helper()
	res := doWith(t, client, http.MethodGet, srv.URL+"/v1/me", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/me: status %d, want 200", res.StatusCode)
	}
	return decode[apigen.Player](t, res)
}

func myResults(t *testing.T, srv *httptest.Server, client *http.Client) []apigen.Result {
	t.Helper()
	return decode[apigen.ResultList](t, doWith(t, client, http.MethodGet, srv.URL+"/v1/me/results", nil, nil)).Results
}

func hasResult(results []apigen.Result, id uuid.UUID) bool {
	return slices.ContainsFunc(results, func(r apigen.Result) bool { return r.ID == id })
}

func submitTest(t *testing.T, srv *httptest.Server, client *http.Client, key string, body any) apigen.Result {
	t.Helper()
	res := submit(t, srv, client, key, body)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/results with key %s: status %d, want 201", key, res.StatusCode)
	}
	return decode[apigen.Result](t, res)
}

func (p *racer) waitForError(t *testing.T) *racepb.Error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for {
		_, data, err := p.conn.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		m := &racepb.ServerMessage{}
		if err := proto.Unmarshal(data, m); err != nil {
			t.Fatal(err)
		}
		if m.GetError() != nil {
			return m.GetError()
		}
	}
}

func TestSignIn(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	ann := me(t, srv, newAccount(t, srv, "ann", "Ann"))
	browser := newGuest(t, srv)
	guestCookie := cookieIn(t, srv, browser)

	res := signIn(t, srv, browser, "ann")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("sign in: status %d, want 200", res.StatusCode)
	}
	if c := sessionCookie(t, res); c.MaxAge <= 0 {
		t.Errorf("sign in set %+v, want a new session cookie", c)
	}
	got := decode[apigen.SignedIn](t, res)
	if got.Player.ID != ann.ID || got.Player.Kind != apigen.PlayerKindUser || got.GuestResult != nil {
		t.Errorf("sign in = %+v, want Ann's account and nothing offered", got)
	}
	if now := me(t, srv, browser); now.ID != ann.ID || now.Kind != apigen.PlayerKindUser {
		t.Errorf("GET /v1/me after signing in = %+v, want Ann's account", now)
	}
	wantError(t, do(t, srv, http.MethodGet, "/v1/me", guestCookie, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)

	fresh := withJar(t, srv)
	signedInAs(t, srv, fresh, "ann")
	if now := me(t, srv, fresh); now.ID != ann.ID {
		t.Errorf("a browser with no cookie signed in as %v, want Ann", now.ID)
	}
}

func TestSignInRefuses(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann", "bob")))
	newAccount(t, srv, "ann", "Ann")

	for _, c := range []struct {
		name   string
		token  string
		status int
		code   apigen.ErrorCode
	}{
		{"no token", "", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"unknown token", "nobody", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"disabled Firebase user", "disabled", http.StatusForbidden, apigen.ErrorCodeAccountBanned},
		{"Firebase is down", "outage", http.StatusInternalServerError, apigen.ErrorCodeInternal},
		{"no account for this Firebase user", "bob", http.StatusNotFound, apigen.ErrorCodeNoAccount},
	} {
		t.Run(c.name, func(t *testing.T) {
			browser := newGuest(t, srv)
			guest := me(t, srv, browser)
			res := signIn(t, srv, browser, c.token)
			wantError(t, res, c.status, c.code)
			if len(res.Cookies()) != 0 {
				t.Errorf("a refused sign-in set cookies: %v", res.Header.Values("Set-Cookie"))
			}
			if now := me(t, srv, browser); now.ID != guest.ID {
				t.Errorf("after the refusal the browser is %v, want the same guest %v", now.ID, guest.ID)
			}
		})
	}
}

func TestSignInBanned(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	ann := newAccount(t, srv, "ann", "Ann")
	id := me(t, srv, ann).ID
	if _, err := st.BanAccount(t.Context(), "Ann", time.Now()); err != nil {
		t.Fatal(err)
	}

	wantError(t, doWith(t, ann, http.MethodGet, srv.URL+"/v1/me", nil, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
	wantError(t, profileOf(t, srv, "Ann"), http.StatusNotFound, apigen.ErrorCodePlayerNotFound)
	browser := newGuest(t, srv)
	guest := me(t, srv, browser)
	res := signIn(t, srv, browser, "ann")
	wantError(t, res, http.StatusForbidden, apigen.ErrorCodeAccountBanned)
	if len(res.Cookies()) != 0 {
		t.Errorf("the refused sign-in set cookies: %v", res.Header.Values("Set-Cookie"))
	}
	if now := me(t, srv, browser); now.ID != guest.ID {
		t.Errorf("after the refusal the browser is %v, want the same guest %v", now.ID, guest.ID)
	}

	if _, err := st.UnbanAccount(t.Context(), "Ann"); err != nil {
		t.Fatal(err)
	}
	signedInAs(t, srv, browser, "ann")
	if now := me(t, srv, browser); now.ID != id {
		t.Errorf("after the unban the browser is %v, want Ann %v", now.ID, id)
	}
}

func TestSignInOffersTheLastGuestResult(t *testing.T) {
	t.Parallel()
	var later atomic.Int64
	cfg := withAccounts(newFakeAccounts("ann", "bob"))
	cfg.Now = func() time.Time { return time.Now().Add(time.Duration(later.Load())) }
	srv, st, _ := newTestAPI(t, cfg)
	seedText(t, st)
	account := newAccount(t, srv, "ann", "Ann")

	guestTypes := func(t *testing.T) (*http.Client, apigen.Player, apigen.Result) {
		t.Helper()
		browser := newGuest(t, srv)
		timed := getWords(t, srv, "time", 15)
		submitTest(t, srv, browser, "time", wordsBody(timed, typePerfectly(strings.Join(timed.Words, " "), 100)[:141]))
		counted := getWords(t, srv, "words", 10)
		words := submitTest(t, srv, browser, "words", wordsBody(counted, typePerfectly(strings.Join(counted.Words, " "), 100)))
		guest := me(t, srv, browser)
		err := results.New(st).SaveRace(t.Context(), store.NewRace{
			ID:           uuid.New(),
			RoomCode:     "K7M2QX",
			Kind:         "private",
			TextID:       sampleTextID,
			RulesVersion: engine.RulesVersion,
			StartedAt:    time.Now(),
			FinishedAt:   time.Now(),
			Participants: []store.NewRaceParticipant{{
				PlayerID: guest.ID,
				Position: 1,
				Stats:    engine.Stats{DurationMs: 1900, WPM: 120, RawWPM: 120, Accuracy: 1, Progress: 1},
				Events:   typePerfectly(sampleText, 100),
			}},
		})
		if err != nil {
			t.Fatalf("save the guest's race: %v", err)
		}
		return browser, guest, words
	}

	t.Run("keep", func(t *testing.T) {
		browser, guest, words := guestTypes(t)
		got := signedInAs(t, srv, browser, "ann")
		if got.GuestResult == nil || got.GuestResult.ID != words.ID {
			t.Fatalf("offered %+v, want the words test %v", got.GuestResult, words.ID)
		}

		other := withJar(t, srv)
		signedInAs(t, srv, other, "ann")
		wantError(t, settle(t, srv, other, true), http.StatusNotFound, apigen.ErrorCodeNoGuestResult)

		if res := settle(t, srv, browser, true); res.StatusCode != http.StatusNoContent {
			t.Fatalf("keep: status %d, want 204", res.StatusCode)
		}
		wantError(t, settle(t, srv, browser, true), http.StatusNotFound, apigen.ErrorCodeNoGuestResult)
		if !hasResult(myResults(t, srv, account), words.ID) {
			t.Errorf("the account's results don't have the kept words test %v", words.ID)
		}
		if left, err := st.ResultsByPlayer(t.Context(), guest.ID, store.ResultFilter{Limit: 10}); err != nil || len(left) != 2 {
			t.Errorf("the guest kept %d results, %v; want the time test and the race", len(left), err)
		}
	})

	t.Run("discard", func(t *testing.T) {
		browser, guest, words := guestTypes(t)
		if got := signedInAs(t, srv, browser, "ann"); got.GuestResult == nil || got.GuestResult.ID != words.ID {
			t.Fatalf("offered %+v, want the words test %v", got.GuestResult, words.ID)
		}

		if res := settle(t, srv, browser, false); res.StatusCode != http.StatusNoContent {
			t.Fatalf("discard: status %d, want 204", res.StatusCode)
		}
		wantError(t, settle(t, srv, browser, true), http.StatusNotFound, apigen.ErrorCodeNoGuestResult)
		if hasResult(myResults(t, srv, account), words.ID) {
			t.Errorf("the account has the discarded words test %v", words.ID)
		}
		left, err := st.ResultsByPlayer(t.Context(), guest.ID, store.ResultFilter{Limit: 10})
		if err != nil || !slices.ContainsFunc(left, func(r store.Result) bool { return r.ID == words.ID }) {
			t.Errorf("the guest's results are %v, %v; want the discarded words test still there", left, err)
		}
	})

	t.Run("never from an account", func(t *testing.T) {
		browser := newAccount(t, srv, "bob", "Bob")
		counted := getWords(t, srv, "words", 10)
		submitTest(t, srv, browser, "bob", wordsBody(counted, typePerfectly(strings.Join(counted.Words, " "), 100)))

		if got := signedInAs(t, srv, browser, "ann"); got.GuestResult != nil {
			t.Errorf("signing in over Bob's session offered Bob's result %v", got.GuestResult.ID)
		}
		wantError(t, settle(t, srv, browser, true), http.StatusNotFound, apigen.ErrorCodeNoGuestResult)
	})

	t.Run("an hour later", func(t *testing.T) {
		browser, _, _ := guestTypes(t)
		later.Store(int64(61 * time.Minute))
		t.Cleanup(func() { later.Store(0) })

		if got := signedInAs(t, srv, browser, "ann"); got.GuestResult != nil {
			t.Errorf("61 minutes later the sign-in offered %v, want nothing", got.GuestResult.ID)
		}
		wantError(t, settle(t, srv, browser, true), http.StatusNotFound, apigen.ErrorCodeNoGuestResult)
	})
}

func TestSignOutEndsOnlyThisSession(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	laptop := newAccount(t, srv, "ann", "Ann")
	phone := withJar(t, srv)
	signedInAs(t, srv, phone, "ann")
	laptopCookie := cookieIn(t, srv, laptop)

	res := doWith(t, laptop, http.MethodPost, srv.URL+"/v1/sign-out", nil, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("sign out: status %d, want 204", res.StatusCode)
	}
	if c := sessionCookie(t, res); c.Value != "" || c.MaxAge >= 0 {
		t.Errorf("sign out set %+v, want the cookie cleared", c)
	}
	wantError(t, do(t, srv, http.MethodGet, "/v1/me", laptopCookie, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
	if now := me(t, srv, phone); now.Kind != apigen.PlayerKindUser {
		t.Errorf("the other browser is %+v, want still Ann's account", now)
	}

	res = do(t, srv, http.MethodPost, "/v1/sign-out", nil, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("sign out without a session: status %d, want 204", res.StatusCode)
	}
	if c := sessionCookie(t, res); c.MaxAge >= 0 {
		t.Errorf("sign out without a session set %+v, want the cookie cleared", c)
	}
}

func TestSignOutEverywhere(t *testing.T) {
	t.Parallel()
	now := time.Now()
	accounts := newFakeAccounts("bob")
	accounts.signedIn("ann", "uid-ann", now.Add(-5*time.Minute))
	accounts.signedIn("ann-old", "uid-ann", now.Add(-5*time.Minute-time.Second))
	accounts.signedIn("bob-old", "uid-bob", now.Add(-time.Hour))
	cfg := withAccounts(accounts)
	cfg.Now = func() time.Time { return now }
	srv, _, _ := newTestAPI(t, cfg)

	laptop := newAccount(t, srv, "ann", "Ann")
	phone := withJar(t, srv)
	signedInAs(t, srv, phone, "ann")
	newAccount(t, srv, "bob", "Bob")
	guest := newGuest(t, srv)
	racing := enterRoom(t, srv, laptop, createRoom(t, srv, laptop).Code)
	laptopCookie, phoneCookie := cookieIn(t, srv, laptop), cookieIn(t, srv, phone)

	for _, c := range []struct {
		name   string
		client *http.Client
		token  string
		status int
		code   apigen.ErrorCode
	}{
		{"no session", srv.Client(), "ann", http.StatusUnauthorized, apigen.ErrorCodeNoSession},
		{"a guest", guest, "ann", http.StatusForbidden, apigen.ErrorCodeNotAnAccount},
		{"a guest comes before the token", guest, "", http.StatusForbidden, apigen.ErrorCodeNotAnAccount},
		{"no token", phone, "", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"unknown token", phone, "nobody", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"another account's token", phone, "bob", http.StatusForbidden, apigen.ErrorCodeWrongAccount},
		{"another account comes before the time", phone, "bob-old", http.StatusForbidden, apigen.ErrorCodeWrongAccount},
		{"signed in more than 5 minutes ago", phone, "ann-old", http.StatusUnauthorized, apigen.ErrorCodeSignInTooOld},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := signOutEverywhere(t, srv, c.client, c.token)
			wantError(t, res, c.status, c.code)
			if len(res.Cookies()) != 0 {
				t.Errorf("a refusal set cookies: %v", res.Header.Values("Set-Cookie"))
			}
		})
	}
	me(t, srv, laptop)
	me(t, srv, phone)
	if got := accounts.revokedUIDs(); len(got) != 0 {
		t.Errorf("the refusals revoked %v, want nothing", got)
	}

	res := signOutEverywhere(t, srv, phone, "ann")
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("sign out everywhere: status %d, want 204", res.StatusCode)
	}
	if c := sessionCookie(t, res); c.MaxAge >= 0 {
		t.Errorf("sign out everywhere set %+v, want the cookie cleared", c)
	}
	for _, cookie := range []http.Header{laptopCookie, phoneCookie} {
		wantError(t, do(t, srv, http.MethodGet, "/v1/me", cookie, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
	}
	if got := accounts.revokedUIDs(); !slices.Equal(got, []string{"uid-ann"}) {
		t.Errorf("revoked %v, want uid-ann", got)
	}
	if e := racing.waitForError(t); e.GetCode() != racepb.ErrorCode_ERROR_CODE_SIGNED_OUT {
		t.Errorf("the race socket got %v, want SIGNED_OUT", e)
	}
	me(t, srv, guest)
}

func TestSignOutEverywhereWhenFirebaseFails(t *testing.T) {
	t.Parallel()
	accounts := newFakeAccounts("ann")
	accounts.failRevoke = true
	srv, _, _ := newTestAPI(t, withAccounts(accounts))
	laptop := newAccount(t, srv, "ann", "Ann")
	cookie := cookieIn(t, srv, laptop)

	if res := signOutEverywhere(t, srv, laptop, "ann"); res.StatusCode != http.StatusNoContent {
		t.Fatalf("sign out everywhere with Firebase down: status %d, want 204", res.StatusCode)
	}
	wantError(t, do(t, srv, http.MethodGet, "/v1/me", cookie, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}
