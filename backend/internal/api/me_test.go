package api_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/player"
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
