package api_test

import (
	"bytes"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func TestRequestID(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	pattern := regexp.MustCompile(`^[0-9a-f]{32}$`)

	first := do(t, srv, http.MethodGet, "/healthz", nil, nil).Header.Get("X-Request-Id")
	second := do(t, srv, http.MethodGet, "/healthz", nil, nil).Header.Get("X-Request-Id")
	if !pattern.MatchString(first) || !pattern.MatchString(second) {
		t.Fatalf("request ids %q and %q, want 32 hex characters each", first, second)
	}
	if first == second {
		t.Fatalf("two requests got the same id %q", first)
	}
}

func TestCORS(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	preflight := func(origin string) *http.Response {
		return do(t, srv, http.MethodOptions, "/v1/results", http.Header{
			"Origin":                         {origin},
			"Access-Control-Request-Method":  {"POST"},
			"Access-Control-Request-Headers": {"content-type, idempotency-key"},
		}, nil)
	}

	res := preflight(webOrigin)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status %d, want 204", res.StatusCode)
	}
	h := res.Header
	if got := h.Get("Access-Control-Allow-Origin"); got != webOrigin {
		t.Errorf("Allow-Origin %q, want %q", got, webOrigin)
	}
	if got := h.Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("Allow-Credentials %q, want true", got)
	}
	if got := h.Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Idempotency-Key") || !strings.Contains(got, "Authorization") {
		t.Errorf("Allow-Headers %q, want it to include Idempotency-Key and Authorization", got)
	}
	if got := h.Get("Access-Control-Allow-Methods"); !strings.Contains(got, "PUT") || !strings.Contains(got, "PATCH") || !strings.Contains(got, "DELETE") {
		t.Errorf("Allow-Methods %q, want it to include PUT, PATCH and DELETE", got)
	}
	if got := h.Get("Access-Control-Max-Age"); got != "600" {
		t.Errorf("Max-Age %q, want 600", got)
	}
	if got := h.Get("Vary"); !strings.Contains(got, "Origin") {
		t.Errorf("Vary %q, want it to include Origin", got)
	}

	res = do(t, srv, http.MethodGet, "/healthz", http.Header{"Origin": {webOrigin}}, nil)
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != webOrigin {
		t.Errorf("Allow-Origin on a GET %q, want %q", got, webOrigin)
	}

	res = preflight("https://evil.example")
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Allow-Origin for another origin %q, want none", got)
	}
}

func TestBodyRules(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)

	res := do(t, srv, http.MethodPost, "/v1/results", http.Header{"Content-Type": {"text/plain"}}, strings.NewReader("hello"))
	wantError(t, res, http.StatusUnsupportedMediaType, apigen.ErrorCodeUnsupportedMediaType)

	big := bytes.Repeat([]byte(" "), 300<<10)
	res = do(t, srv, http.MethodPost, "/v1/results", http.Header{"Content-Type": {"application/json"}}, bytes.NewReader(big))
	wantError(t, res, http.StatusRequestEntityTooLarge, apigen.ErrorCodeBodyTooLarge)

	res = do(t, srv, http.MethodPost, "/v1/results", http.Header{"Content-Type": {"application/json; charset=utf-8"}}, strings.NewReader("{}"))
	if res.StatusCode == http.StatusUnsupportedMediaType {
		t.Errorf("JSON with a charset got 415")
	}

	res = do(t, srv, http.MethodPost, "/v1/session", nil, nil)
	if res.StatusCode == http.StatusUnsupportedMediaType {
		t.Errorf("a POST with no body got 415")
	}
}

func TestInvalidParams(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)

	res := do(t, srv, http.MethodGet, "/v1/me/results?limit=abc", nil, nil)
	wantError(t, res, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest)
}
