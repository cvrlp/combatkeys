package api_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

const webOrigin = "http://localhost:3000"

var testConfig = api.Config{WebOrigin: webOrigin}

func newTestAPI(t *testing.T, cfg api.Config) (*httptest.Server, *store.Store, *pgxpool.Pool) {
	t.Helper()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	srv := httptest.NewTLSServer(api.NewHandler(st, cfg, slog.New(slog.DiscardHandler)))
	t.Cleanup(srv.Close)
	return srv, st, pool
}

func do(t *testing.T, srv *httptest.Server, method, path string, header http.Header, body io.Reader) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, srv.URL+path, body)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for name, values := range header {
		req.Header[name] = values
	}
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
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
