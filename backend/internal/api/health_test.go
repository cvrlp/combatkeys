package api_test

import (
	"net/http"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func TestHealthz(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)

	res := do(t, srv, http.MethodGet, "/healthz", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", res.StatusCode)
	}
	if got := decode[apigen.Status](t, res); got.Status != "ok" {
		t.Fatalf("status %q, want ok", got.Status)
	}
}

func TestReadyz(t *testing.T) {
	t.Parallel()
	srv, _, pool := newTestAPI(t, testConfig)

	res := do(t, srv, http.MethodGet, "/readyz", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", res.StatusCode)
	}

	pool.Close()
	res = do(t, srv, http.MethodGet, "/readyz", nil, nil)
	wantError(t, res, http.StatusServiceUnavailable, apigen.ErrorCodeNotReady)
}

func TestReadyzDuringADrain(t *testing.T) {
	t.Parallel()
	srv := newDrainedAPI(t)

	res := do(t, srv, http.MethodGet, "/readyz", nil, nil)
	wantError(t, res, http.StatusServiceUnavailable, apigen.ErrorCodeNotReady)
	if res := do(t, srv, http.MethodGet, "/healthz", nil, nil); res.StatusCode != http.StatusOK {
		t.Errorf("/healthz: status %d, want 200", res.StatusCode)
	}
}
