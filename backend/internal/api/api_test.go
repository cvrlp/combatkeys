package api_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

const webOrigin = "http://localhost:3000"

var testConfig = api.Config{WebOrigin: webOrigin, Accounts: &fakeAccounts{}, Captcha: fakeCaptcha{}}

func newTestAPI(t *testing.T, cfg api.Config) (*httptest.Server, *store.Store, *pgxpool.Pool) {
	t.Helper()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	return newTestServer(t, st, cfg), st, pool
}

func newTestServer(t *testing.T, st *store.Store, cfg api.Config) *httptest.Server {
	t.Helper()
	return newGameServer(t, st, cfg, game.DefaultConfig())
}

func newGameServer(t *testing.T, st *store.Store, cfg api.Config, gameCfg game.Config) *httptest.Server {
	t.Helper()
	return newServerWith(t, st, cfg, game.NewService(st, results.New(st), gameCfg, slog.New(slog.DiscardHandler)))
}

func newServerWith(t *testing.T, st *store.Store, cfg api.Config, games *game.Service) *httptest.Server {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	srv := httptest.NewTLSServer(api.NewHandler(st, games, cfg, log))
	t.Cleanup(srv.Close)
	return srv
}

func newDrainedAPI(t *testing.T) *httptest.Server {
	t.Helper()
	st := store.New(storetest.NewDB(t))
	games := game.NewService(st, results.New(st), game.DefaultConfig(), slog.New(slog.DiscardHandler))
	if err := games.Drain(t.Context()); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	return newServerWith(t, st, testConfig, games)
}

func withJar(t *testing.T, srv *httptest.Server) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookie jar: %v", err)
	}
	client := *srv.Client()
	client.Jar = jar
	return &client
}

func do(t *testing.T, srv *httptest.Server, method, path string, header http.Header, body io.Reader) *http.Response {
	t.Helper()
	return doWith(t, srv.Client(), method, srv.URL+path, header, body)
}

func doWith(t *testing.T, client *http.Client, method, url string, header http.Header, body io.Reader) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for name, values := range header {
		req.Header[name] = values
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func decode[T any](t *testing.T, res *http.Response) T {
	t.Helper()
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type %q, want application/json", ct)
	}
	var v T
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return v
}

func wantError(t *testing.T, res *http.Response, status int, code apigen.ErrorCode) {
	t.Helper()
	if res.StatusCode != status {
		t.Fatalf("status %d, want %d", res.StatusCode, status)
	}
	if got := decode[apigen.Error](t, res); got.Code != code {
		t.Fatalf("error code %q, want %q", got.Code, code)
	}
}

func sessionCookie(t *testing.T, res *http.Response) *http.Cookie {
	t.Helper()
	for _, c := range res.Cookies() {
		if c.Name == player.SessionCookie {
			return c
		}
	}
	t.Fatalf("no %s cookie in %v", player.SessionCookie, res.Header.Values("Set-Cookie"))
	return nil
}
