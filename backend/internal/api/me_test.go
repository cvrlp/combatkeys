package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func TestUpdateMe(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	client := withJar(t, srv)
	if res := doWith(t, client, http.MethodPost, srv.URL+"/v1/session", nil, nil); res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/session: status %d, want 201", res.StatusCode)
	}
	jsonHeader := http.Header{"Content-Type": {"application/json"}}
	patch := func(body io.Reader) *http.Response {
		return doWith(t, client, http.MethodPatch, srv.URL+"/v1/me", jsonHeader, body)
	}

	res := patch(strings.NewReader(`{"nickname":"Typist_1"}`))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("nickname: status %d, want 200", res.StatusCode)
	}
	if got := decode[apigen.Player](t, res); got.Nickname != "Typist_1" || got.GhostConsent != nil {
		t.Errorf("after the nickname change %+v, want Typist_1 with no ghost consent", got)
	}

	res = patch(strings.NewReader(`{"ghostConsent":true}`))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("ghost consent: status %d, want 200", res.StatusCode)
	}
	if got := decode[apigen.Player](t, res); got.Nickname != "Typist_1" || got.GhostConsent == nil || !*got.GhostConsent {
		t.Errorf("after the consent change %+v, want Typist_1 with ghost consent true", got)
	}

	wantError(t, patch(strings.NewReader(`{"nickname":"ab"}`)), http.StatusBadRequest, apigen.ErrorCodeInvalidNickname)
	wantError(t, patch(strings.NewReader(`{"nickname":"Big_Ass"}`)), http.StatusBadRequest, apigen.ErrorCodeNameNotAllowed)
	wantError(t, patch(strings.NewReader(`{"wpm":1}`)), http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)
	wantError(t, patch(strings.NewReader(`{"ghostConsent":false}{"nickname":"Sneaky_1"}`)), http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)

	streamed := io.MultiReader(
		strings.NewReader(`{"nickname":"`),
		strings.NewReader(strings.Repeat("a", 300<<10)),
		strings.NewReader(`"}`),
	)
	wantError(t, patch(streamed), http.StatusRequestEntityTooLarge, apigen.ErrorCodeBodyTooLarge)

	res = do(t, srv, http.MethodPatch, "/v1/me", jsonHeader, strings.NewReader(`{"nickname":"Typist_2"}`))
	wantError(t, res, http.StatusUnauthorized, apigen.ErrorCodeNoSession)

	res = doWith(t, client, http.MethodGet, srv.URL+"/v1/me", nil, nil)
	if got := decode[apigen.Player](t, res); got.Nickname != "Typist_1" || got.GhostConsent == nil || !*got.GhostConsent {
		t.Errorf("after the rejected changes %+v, want Typist_1 with ghost consent true", got)
	}
}

func TestDeleteMe(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, api.Config{WebOrigin: webOrigin, CookieDomain: "combatkeys.com"})
	res := do(t, srv, http.MethodPost, "/v1/session", nil, nil)
	cookie := http.Header{"Cookie": {player.SessionCookie + "=" + sessionCookie(t, res).Value}}

	res = do(t, srv, http.MethodDelete, "/v1/me", cookie, nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /v1/me: status %d, want 204", res.StatusCode)
	}
	if c := sessionCookie(t, res); c.Value != "" || c.MaxAge >= 0 || c.Path != "/" || c.Domain != "combatkeys.com" {
		t.Errorf("cookie %q, want an empty value with Max-Age=0, Path=/ and Domain=combatkeys.com", res.Header.Get("Set-Cookie"))
	}

	res = do(t, srv, http.MethodGet, "/v1/me", cookie, nil)
	wantError(t, res, http.StatusUnauthorized, apigen.ErrorCodeNoSession)

	res = do(t, srv, http.MethodDelete, "/v1/me", cookie, nil)
	wantError(t, res, http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}

func TestGuestCantTakeAnAccountsName(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	newAccount(t, srv, "ann", "Ann")
	guest := newGuest(t, srv)
	rename := func(nickname string) *http.Response {
		body := strings.NewReader(`{"nickname":"` + nickname + `"}`)
		return doWith(t, guest, http.MethodPatch, srv.URL+"/v1/me", http.Header{"Content-Type": {"application/json"}}, body)
	}

	for _, name := range []string{"Ann", "ann", "ANN"} {
		wantError(t, rename(name), http.StatusConflict, apigen.ErrorCodeNameTaken)
	}
	if res := rename("Annie"); res.StatusCode != http.StatusOK {
		t.Errorf("rename to Annie: status %d, want 200", res.StatusCode)
	}
}

func renameAs(t *testing.T, srv *httptest.Server, client *http.Client, body string) *http.Response {
	t.Helper()
	return doWith(t, client, http.MethodPatch, srv.URL+"/v1/me", http.Header{"Content-Type": {"application/json"}}, strings.NewReader(body))
}

func deleteMe(t *testing.T, srv *httptest.Server, client *http.Client, token string) *http.Response {
	t.Helper()
	return doWith(t, client, http.MethodDelete, srv.URL+"/v1/me", withBearer(token), nil)
}

func TestRenameAccount(t *testing.T) {
	t.Parallel()
	start := time.Now().Truncate(time.Microsecond)
	var elapsed atomic.Int64
	cfg := withAccounts(newFakeAccounts("ann", "bob"))
	cfg.Now = func() time.Time { return start.Add(time.Duration(elapsed.Load())) }
	srv, _, _ := newTestAPI(t, cfg)
	newAccount(t, srv, "bob", "Bob")
	ann := newAccount(t, srv, "ann", "ann")
	renamed := func(t *testing.T, body string) apigen.Player {
		t.Helper()
		res := renameAs(t, srv, ann, body)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("PATCH /v1/me %s: status %d, want 200", body, res.StatusCode)
		}
		return decode[apigen.Player](t, res)
	}
	day := 24 * time.Hour

	wantError(t, renameAs(t, srv, ann, `{"nickname":"ab"}`), http.StatusBadRequest, apigen.ErrorCodeInvalidUsername)
	wantError(t, renameAs(t, srv, ann, `{"nickname":".ann"}`), http.StatusBadRequest, apigen.ErrorCodeInvalidUsername)
	wantError(t, renameAs(t, srv, ann, `{"nickname":"Big_Ass"}`), http.StatusBadRequest, apigen.ErrorCodeNameNotAllowed)
	wantError(t, renameAs(t, srv, ann, `{"nickname":"BOB"}`), http.StatusConflict, apigen.ErrorCodeNameTaken)

	if got := renamed(t, `{"nickname":"Ann"}`); got.Nickname != "Ann" || got.NameChangedAt == nil || !got.NameChangedAt.Equal(start) {
		t.Errorf("the first change, only capitals = %+v, want Ann changed at %v", got, start)
	}

	elapsed.Store(int64(29 * day))
	wantError(t, renameAs(t, srv, ann, `{"nickname":"Anna"}`), http.StatusConflict, apigen.ErrorCodeNameChangeTooSoon)
	wantError(t, renameAs(t, srv, ann, `{"nickname":"ann"}`), http.StatusConflict, apigen.ErrorCodeNameChangeTooSoon)
	wantError(t, renameAs(t, srv, ann, `{"nickname":"BOB"}`), http.StatusConflict, apigen.ErrorCodeNameChangeTooSoon)
	wantError(t, renameAs(t, srv, ann, `{"nickname":"ab"}`), http.StatusBadRequest, apigen.ErrorCodeInvalidUsername)
	got := renamed(t, `{"nickname":"Ann","ghostConsent":true}`)
	if got.Nickname != "Ann" || !got.NameChangedAt.Equal(start) || got.GhostConsent == nil || !*got.GhostConsent {
		t.Errorf("the same name with a consent change = %+v, want Ann still changed at %v, and the consent saved", got, start)
	}

	elapsed.Store(int64(30*day - time.Second))
	wantError(t, renameAs(t, srv, ann, `{"nickname":"Anna"}`), http.StatusConflict, apigen.ErrorCodeNameChangeTooSoon)

	elapsed.Store(int64(30 * day))
	if got := renamed(t, `{"nickname":"Anna"}`); got.Nickname != "Anna" || !got.NameChangedAt.Equal(start.Add(30*day)) {
		t.Errorf("a change 30 days later = %+v, want Anna changed at %v", got, start.Add(30*day))
	}
	if got := me(t, srv, ann); got.Nickname != "Anna" {
		t.Errorf("GET /v1/me says %q, want Anna", got.Nickname)
	}
}

func TestDeleteAccount(t *testing.T) {
	t.Parallel()
	now := time.Now()
	accounts := newFakeAccounts("bob")
	accounts.signedIn("ann", "uid-ann", now)
	accounts.signedIn("ann-old", "uid-ann", now.Add(-6*time.Minute))
	cfg := withAccounts(accounts)
	cfg.Now = func() time.Time { return now }
	srv, st, _ := newTestAPI(t, cfg)
	seedText(t, st)
	newAccount(t, srv, "bob", "Bob")
	laptop := newAccount(t, srv, "ann", "Ann")
	phone := withJar(t, srv)
	signedInAs(t, srv, phone, "ann")
	ann := me(t, srv, laptop)
	submitOK(t, srv, laptop, "before", typePerfectly(sampleText, 100))
	racing := enterRoom(t, srv, laptop, createRoom(t, srv, laptop).Code)
	laptopCookie, phoneCookie := cookieIn(t, srv, laptop), cookieIn(t, srv, phone)

	for _, c := range []struct {
		name   string
		token  string
		status int
		code   apigen.ErrorCode
	}{
		{"no token", "", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"another account's token", "bob", http.StatusForbidden, apigen.ErrorCodeWrongAccount},
		{"signed in 6 minutes ago", "ann-old", http.StatusUnauthorized, apigen.ErrorCodeSignInTooOld},
	} {
		t.Run(c.name, func(t *testing.T) {
			res := deleteMe(t, srv, laptop, c.token)
			wantError(t, res, c.status, c.code)
			if len(res.Cookies()) != 0 {
				t.Errorf("a refused delete set cookies: %v", res.Header.Values("Set-Cookie"))
			}
		})
	}
	if got := me(t, srv, laptop); got.ID != ann.ID {
		t.Fatalf("after the refusals the laptop is %v, want Ann", got.ID)
	}
	if got := accounts.deletedUIDs(); len(got) != 0 {
		t.Errorf("the refusals deleted Firebase users %v", got)
	}

	res := deleteMe(t, srv, laptop, "ann")
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete the account: status %d, want 204", res.StatusCode)
	}
	if c := sessionCookie(t, res); c.MaxAge >= 0 {
		t.Errorf("the delete set %+v, want the cookie cleared", c)
	}
	for _, cookie := range []http.Header{laptopCookie, phoneCookie} {
		wantError(t, do(t, srv, http.MethodGet, "/v1/me", cookie, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
	}
	if left, err := st.ResultsByPlayer(t.Context(), ann.ID, store.ResultFilter{Limit: 10}); err != nil || len(left) != 0 {
		t.Errorf("after the delete Ann still has %d results, %v", len(left), err)
	}
	if got := accounts.deletedUIDs(); !slices.Equal(got, []string{"uid-ann"}) {
		t.Errorf("deleted Firebase users %v, want uid-ann", got)
	}
	if e := racing.waitForError(t); e.GetCode() != racepb.ErrorCode_ERROR_CODE_SIGNED_OUT {
		t.Errorf("the race socket got %v, want SIGNED_OUT", e)
	}
	if check := decode[apigen.UsernameCheck](t, do(t, srv, http.MethodGet, "/v1/usernames/Ann", nil, nil)); !check.Available {
		t.Errorf("after the delete the name Ann is %+v, want it free again", check)
	}
}

func TestDeleteAccountWhenFirebaseFails(t *testing.T) {
	t.Parallel()
	accounts := newFakeAccounts("ann")
	accounts.failDelete = true
	srv, _, _ := newTestAPI(t, withAccounts(accounts))
	laptop := newAccount(t, srv, "ann", "Ann")
	cookie := cookieIn(t, srv, laptop)

	if res := deleteMe(t, srv, laptop, "ann"); res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete with Firebase down: status %d, want 204", res.StatusCode)
	}
	wantError(t, do(t, srv, http.MethodGet, "/v1/me", cookie, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}

func TestDeletingAGuestClosesItsRaces(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	guest := newGuest(t, srv)
	racing := enterRoom(t, srv, guest, createRoom(t, srv, guest).Code)

	if res := deleteMe(t, srv, guest, ""); res.StatusCode != http.StatusNoContent {
		t.Fatalf("a guest deletes itself: status %d, want 204", res.StatusCode)
	}
	if e := racing.waitForError(t); e.GetCode() != racepb.ErrorCode_ERROR_CODE_SIGNED_OUT {
		t.Errorf("the guest's race socket got %v, want SIGNED_OUT", e)
	}
}

func TestDeleteAccountDuringARace(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	seedText(t, st)
	gameCfg := game.DefaultConfig()
	gameCfg.Countdown = 200 * time.Millisecond
	srv := newGameServer(t, st, withAccounts(newFakeAccounts("ann")), gameCfg)
	annClient, bobClient := newAccount(t, srv, "ann", "Ann"), newGuest(t, srv)
	bobID := me(t, srv, bobClient).ID
	code := createRoom(t, srv, annClient).Code
	ann, bob := enterRoom(t, srv, annClient, code), enterRoom(t, srv, bobClient, code)
	ann.waitFor(t, func(m *racepb.ServerMessage) bool { return len(m.GetRoomState().GetMembers()) == 2 })

	ann.send(t, &racepb.ClientMessage{Body: &racepb.ClientMessage_Ready{Ready: &racepb.Ready{}}})
	countdown := ann.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetCountdown() != nil }).GetCountdown()
	time.Sleep(time.Until(time.UnixMilli(countdown.GetStartAt())))
	if res := deleteMe(t, srv, annClient, "ann"); res.StatusCode != http.StatusNoContent {
		t.Fatalf("Ann deletes her account mid-race: status %d, want 204", res.StatusCode)
	}
	if e := ann.waitForError(t); e.GetCode() != racepb.ErrorCode_ERROR_CODE_SIGNED_OUT {
		t.Errorf("Ann's race socket got %v, want SIGNED_OUT", e)
	}
	bob.typeTheRace(t, 65)

	placings := bob.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetRaceResults() != nil }).GetRaceResults().GetPlacings()
	if len(placings) == 0 || placings[0].GetPlayerId() != bobID.String() {
		t.Errorf("placings %v, want Bob first", placings)
	}
	var saved []string
	rows, err := pool.Query(t.Context(), "SELECT player_id::text FROM race_participants")
	if err == nil {
		for rows.Next() {
			var id string
			if err = rows.Scan(&id); err != nil {
				break
			}
			saved = append(saved, id)
		}
		rows.Close()
	}
	if err != nil || !slices.Equal(saved, []string{bobID.String()}) {
		t.Errorf("the race was saved with %v (err %v), want Bob alone", saved, err)
	}
	if history := myResults(t, srv, bobClient); len(history) != 1 || history[0].Mode != apigen.ResultModeRace {
		t.Errorf("Bob's history %+v, want the race", history)
	}
}
