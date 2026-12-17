package api_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func TestCreateSession(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	client := withJar(t, srv)

	res := doWith(t, client, http.MethodPost, srv.URL+"/v1/session", nil, nil)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("first session: status %d, want 201", res.StatusCode)
	}
	c := sessionCookie(t, res)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 31536000 || c.Domain != "" {
		t.Errorf("cookie %q, want HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=31536000 and no Domain", res.Header.Get("Set-Cookie"))
	}
	created := decode[apigen.Player](t, res)
	if err := player.ValidateNickname(created.Nickname); err != nil {
		t.Errorf("nickname %q: %v", created.Nickname, err)
	}
	if created.GhostConsent != nil {
		t.Errorf("ghostConsent %v, want null", *created.GhostConsent)
	}
	if created.Kind != apigen.PlayerKindGuest || created.NameChangedAt != nil {
		t.Errorf("kind %q and nameChangedAt %v, want a guest with no name change", created.Kind, created.NameChangedAt)
	}

	res = doWith(t, client, http.MethodPost, srv.URL+"/v1/session", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("second session: status %d, want 200", res.StatusCode)
	}
	if len(res.Cookies()) != 0 {
		t.Errorf("an existing session got a new cookie: %v", res.Header.Values("Set-Cookie"))
	}
	if got := decode[apigen.Player](t, res); got.ID != created.ID {
		t.Errorf("second session id %s, want %s", got.ID, created.ID)
	}

	res = doWith(t, client, http.MethodGet, srv.URL+"/v1/me", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/me: status %d, want 200", res.StatusCode)
	}
	if got := decode[apigen.Player](t, res); got.ID != created.ID || got.Nickname != created.Nickname {
		t.Errorf("GET /v1/me %+v, want %+v", got, created)
	}
}

func TestSessionCookieDomain(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, api.Config{WebOrigin: webOrigin, CookieDomain: "combatkeys.com"})

	res := do(t, srv, http.MethodPost, "/v1/session", nil, nil)
	if c := sessionCookie(t, res); c.Domain != "combatkeys.com" {
		t.Errorf("cookie domain %q, want combatkeys.com", c.Domain)
	}
}

func TestUnknownSession(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	garbage := http.Header{"Cookie": {player.SessionCookie + "=garbage"}}

	res := do(t, srv, http.MethodGet, "/v1/me", nil, nil)
	wantError(t, res, http.StatusUnauthorized, apigen.ErrorCodeNoSession)

	res = do(t, srv, http.MethodGet, "/v1/me", garbage, nil)
	wantError(t, res, http.StatusUnauthorized, apigen.ErrorCodeNoSession)

	res = do(t, srv, http.MethodPost, "/v1/session", garbage, nil)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/session with a garbage cookie: status %d, want 201", res.StatusCode)
	}
	if c := sessionCookie(t, res); c.Value == "garbage" {
		t.Error("the garbage cookie was kept")
	}
}

func TestSessionExpiry(t *testing.T) {
	t.Parallel()
	srv, st, _ := newTestAPI(t, testConfig)
	res := do(t, srv, http.MethodPost, "/v1/session", nil, nil)
	cookie := http.Header{"Cookie": {player.SessionCookie + "=" + sessionCookie(t, res).Value}}

	daysLater := func(days int) *httptest.Server {
		return newTestServer(t, st, api.Config{
			WebOrigin: webOrigin,
			Now:       func() time.Time { return time.Now().AddDate(0, 0, days) },
		})
	}

	res = do(t, daysLater(364), http.MethodGet, "/v1/me", cookie, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("364 days later: status %d, want 200", res.StatusCode)
	}
	res = do(t, daysLater(366), http.MethodGet, "/v1/me", cookie, nil)
	wantError(t, res, http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}

func TestNewGuestNeverGetsAnAccountsName(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		draws []string
		want  string
		calls int
	}{
		{"draws again while the name is taken", []string{"Ann", "ANN", "Bob"}, "Bob", 3},
		{"keeps the fifth draw", []string{"Ann", "ann", "ANN", "aNN", "Ann", "Bob"}, "Ann", 5},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var mu sync.Mutex
			calls := 0
			cfg := testConfig
			cfg.NewNickname = func() string {
				mu.Lock()
				defer mu.Unlock()
				calls++
				return c.draws[calls-1]
			}
			srv, st, _ := newTestAPI(t, cfg)
			_, hash := player.NewSessionToken()
			guest, err := st.CreateGuest(t.Context(), "Someone", hash, time.Now().Add(time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			_, hash = player.NewSessionToken()
			account := store.NewAccount{FirebaseUID: "uid-ann", Username: "ann", TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour)}
			if _, err := st.CreateAccount(t.Context(), guest.ID, account); err != nil {
				t.Fatal(err)
			}

			res := do(t, srv, http.MethodPost, "/v1/session", nil, nil)
			if res.StatusCode != http.StatusCreated {
				t.Fatalf("POST /v1/session: status %d, want 201", res.StatusCode)
			}
			got := decode[apigen.Player](t, res).Nickname
			mu.Lock()
			defer mu.Unlock()
			if got != c.want || calls != c.calls {
				t.Errorf("the new guest is %q after %d draws, want %q after %d", got, calls, c.want, c.calls)
			}
		})
	}
}
