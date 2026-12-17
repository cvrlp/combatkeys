package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/player"
)

func withAccounts(accounts *fakeAccounts) api.Config {
	cfg := testConfig
	cfg.Accounts = accounts
	return cfg
}

func signUpRequest(t *testing.T, srv *httptest.Server, authorization, username, captchaToken string) *http.Request {
	t.Helper()
	body, err := json.Marshal(map[string]string{"username": username, "captchaToken": captchaToken})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL+"/v1/account", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	return req
}

func signUp(t *testing.T, srv *httptest.Server, client *http.Client, token, username string) *http.Response {
	t.Helper()
	res, err := client.Do(signUpRequest(t, srv, "Bearer "+token, username, "pass"))
	if err != nil {
		t.Fatalf("POST /v1/account: %v", err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func newAccount(t *testing.T, srv *httptest.Server, token, username string) *http.Client {
	t.Helper()
	client := newGuest(t, srv)
	if res := signUp(t, srv, client, token, username); res.StatusCode != http.StatusCreated {
		t.Fatalf("sign up as %s: status %d, want 201", username, res.StatusCode)
	}
	return client
}

func cookieIn(t *testing.T, srv *httptest.Server, client *http.Client) http.Header {
	t.Helper()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range client.Jar.Cookies(u) {
		if c.Name == player.SessionCookie {
			return http.Header{"Cookie": {c.Name + "=" + c.Value}}
		}
	}
	t.Fatal("the client has no session cookie")
	return nil
}

func TestCreateAccount(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	seedText(t, st)
	client := newGuest(t, srv)
	result := submitOK(t, srv, client, "first", typePerfectly(sampleText, 100))
	guest := decode[apigen.Player](t, doWith(t, client, http.MethodGet, srv.URL+"/v1/me", nil, nil))
	guestCookie := cookieIn(t, srv, client)

	res := signUp(t, srv, client, "ann", "Ann_K")
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("sign up: status %d, want 201", res.StatusCode)
	}
	accountCookie := http.Header{"Cookie": {player.SessionCookie + "=" + sessionCookie(t, res).Value}}
	got := decode[apigen.Player](t, res)
	if got.ID != guest.ID || got.Kind != apigen.PlayerKindUser || got.Nickname != "Ann_K" || got.NameChangedAt != nil {
		t.Errorf("sign up = %+v, want the guest's ID as the account Ann_K with no name change yet", got)
	}

	wantError(t, do(t, srv, http.MethodGet, "/v1/me", guestCookie, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
	list := decode[apigen.ResultList](t, do(t, srv, http.MethodGet, "/v1/me/results", accountCookie, nil))
	if len(list.Results) != 1 || list.Results[0].ID != result.ID {
		t.Errorf("the account's results are %+v, want the guest's result %s", list.Results, result.ID)
	}
	if me := decode[apigen.Player](t, do(t, srv, http.MethodGet, "/v1/me", accountCookie, nil)); me.Kind != apigen.PlayerKindUser {
		t.Errorf("GET /v1/me with the new cookie says kind %q, want user", me.Kind)
	}
}

func TestCreateAccountRefuses(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann", "bob")))
	ann := newAccount(t, srv, "ann", "Ann")

	for _, c := range []struct {
		name          string
		client        func() *http.Client
		authorization string
		username      string
		captchaToken  string
		status        int
		code          apigen.ErrorCode
	}{
		{"no session", srv.Client, "Bearer bob", "Bob", "pass", http.StatusUnauthorized, apigen.ErrorCodeNoSession},
		{"no session comes before a bad name", srv.Client, "Bearer bob", "ab", "pass", http.StatusUnauthorized, apigen.ErrorCodeNoSession},
		{"already an account", func() *http.Client { return ann }, "Bearer bob", "Bob", "pass", http.StatusConflict, apigen.ErrorCodeAlreadySignedIn},
		{"too short", nil, "Bearer bob", "ab", "pass", http.StatusBadRequest, apigen.ErrorCodeInvalidUsername},
		{"starts with a dot", nil, "Bearer bob", ".bob", "pass", http.StatusBadRequest, apigen.ErrorCodeInvalidUsername},
		{"a bad name comes before a bad token", nil, "Bearer nobody", "ab", "pass", http.StatusBadRequest, apigen.ErrorCodeInvalidUsername},
		{"blocked name", nil, "Bearer bob", "Big_Ass", "pass", http.StatusBadRequest, apigen.ErrorCodeNameNotAllowed},
		{"bot check failed", nil, "Bearer bob", "Bob", "fail", http.StatusBadRequest, apigen.ErrorCodeCaptchaFailed},
		{"the bot check comes before the token", nil, "Bearer nobody", "Bob", "fail", http.StatusBadRequest, apigen.ErrorCodeCaptchaFailed},
		{"unknown token", nil, "Bearer nobody", "Bob", "pass", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"no token", nil, "", "Bob", "pass", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"empty token", nil, "Bearer ", "Bob", "pass", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"not a bearer token", nil, "Basic bob", "Bob", "pass", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"disabled Firebase user", nil, "Bearer disabled", "Bob", "pass", http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken},
		{"Firebase is down", nil, "Bearer outage", "Bob", "pass", http.StatusInternalServerError, apigen.ErrorCodeInternal},
		{"name taken", nil, "Bearer bob", "ANN", "pass", http.StatusConflict, apigen.ErrorCodeNameTaken},
		{"the Firebase user has an account", nil, "Bearer ann", "Annie", "pass", http.StatusConflict, apigen.ErrorCodeAccountExists},
		{"the Firebase user has an account with this name", nil, "Bearer ann", "ann", "pass", http.StatusConflict, apigen.ErrorCodeAccountExists},
	} {
		t.Run(c.name, func(t *testing.T) {
			var client *http.Client
			if c.client != nil {
				client = c.client()
			} else {
				client = newGuest(t, srv)
			}
			res, err := client.Do(signUpRequest(t, srv, c.authorization, c.username, c.captchaToken))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = res.Body.Close() })
			wantError(t, res, c.status, c.code)
			if len(res.Cookies()) != 0 {
				t.Errorf("a refused sign-up set cookies: %v", res.Header.Values("Set-Cookie"))
			}
			if c.client == nil {
				me := decode[apigen.Player](t, doWith(t, client, http.MethodGet, srv.URL+"/v1/me", nil, nil))
				if me.Kind != apigen.PlayerKindGuest {
					t.Errorf("after the refusal the player is %+v, want the same guest", me)
				}
			}
		})
	}
}

func TestSignUpSentTwice(t *testing.T) {
	t.Parallel()
	accounts := newFakeAccounts("ann")
	accounts.meet = &sync.WaitGroup{}
	accounts.meet.Add(2)
	srv, _, _ := newTestAPI(t, withAccounts(accounts))
	cookie := cookieIn(t, srv, newGuest(t, srv))

	type answer struct {
		res *http.Response
		err error
	}
	answers := make(chan answer, 2)
	for range 2 {
		req := signUpRequest(t, srv, "Bearer ann", "Ann", "pass")
		req.Header.Set("Cookie", cookie.Get("Cookie"))
		go func() {
			res, err := srv.Client().Do(req)
			answers <- answer{res, err}
		}()
	}

	var got []string
	for range 2 {
		a := <-answers
		if a.err != nil {
			t.Fatal(a.err)
		}
		t.Cleanup(func() { _ = a.res.Body.Close() })
		if a.res.StatusCode == http.StatusCreated {
			got = append(got, "created")
			continue
		}
		got = append(got, string(decode[apigen.Error](t, a.res).Code))
	}
	slices.Sort(got)
	if want := []string{"account_exists", "created"}; !slices.Equal(got, want) {
		t.Errorf("the same sign-up sent twice at once: %q, want %q", got, want)
	}
}

func TestCheckUsername(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	newAccount(t, srv, "ann", "Ann")
	guest := newGuest(t, srv)
	rename := strings.NewReader(`{"nickname":"Typist_1"}`)
	if res := doWith(t, guest, http.MethodPatch, srv.URL+"/v1/me", http.Header{"Content-Type": {"application/json"}}, rename); res.StatusCode != http.StatusOK {
		t.Fatalf("rename the guest: status %d, want 200", res.StatusCode)
	}

	for name, want := range map[string]string{
		"Annie":    "",
		"typist_1": "",
		"ANN":      "taken",
		"ann":      "taken",
		"ab":       "invalid",
		".ann":     "invalid",
		"a b c":    "invalid",
		"Big_Ass":  "not_allowed",
	} {
		res := do(t, srv, http.MethodGet, "/v1/usernames/"+url.PathEscape(name), nil, nil)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("check %q: status %d, want 200", name, res.StatusCode)
		}
		got := decode[apigen.UsernameCheck](t, res)
		problem := ""
		if got.Problem != nil {
			problem = string(*got.Problem)
		}
		if problem != want || got.Available != (want == "") {
			t.Errorf("check %q = available %v, problem %q; want problem %q", name, got.Available, problem, want)
		}
	}
}

func TestSigningUpShowsInTheRoom(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, withAccounts(newFakeAccounts("ann")))
	host, friend := newGuest(t, srv), newGuest(t, srv)
	code := createRoom(t, srv, host).Code
	watcher := enterRoom(t, srv, host, code)
	enterRoom(t, srv, friend, code)
	watcher.waitFor(t, func(m *racepb.ServerMessage) bool { return len(m.GetRoomState().GetMembers()) == 2 })

	if res := signUp(t, srv, friend, "ann", "Ann_K"); res.StatusCode != http.StatusCreated {
		t.Fatalf("sign up: status %d, want 201", res.StatusCode)
	}

	state := watcher.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetRoomState() != nil }).GetRoomState()
	if got := state.GetMembers()[1].GetNickname(); got != "Ann_K" {
		t.Errorf("the host sees %q, want Ann_K", got)
	}
}
