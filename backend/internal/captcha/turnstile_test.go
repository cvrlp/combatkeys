package captcha

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func newSiteverify(t *testing.T, status int, body string) (*Turnstile, chan url.Values) {
	t.Helper()
	requests := make(chan url.Values, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		requests <- r.PostForm
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	tt := NewTurnstile("secret-1")
	tt.url = srv.URL
	return tt, requests
}

func TestNewTurnstile(t *testing.T) {
	t.Parallel()
	tt := NewTurnstile("secret-1")
	if tt.url != "https://challenges.cloudflare.com/turnstile/v0/siteverify" || tt.timeout != 5*time.Second {
		t.Errorf("NewTurnstile = url %q, timeout %v; want Cloudflare's siteverify and 5s", tt.url, tt.timeout)
	}
}

func TestCheckPasses(t *testing.T) {
	t.Parallel()
	tt, requests := newSiteverify(t, http.StatusOK, `{"success":true}`)

	if err := tt.Check(t.Context(), "token-1"); err != nil {
		t.Fatalf("Check = %v, want nil", err)
	}
	if form := <-requests; form.Get("secret") != "secret-1" || form.Get("response") != "token-1" {
		t.Errorf("siteverify got %v, want the secret and the token as form fields", form)
	}
}

func TestCheckFails(t *testing.T) {
	t.Parallel()
	tt, _ := newSiteverify(t, http.StatusOK, `{"success":false,"error-codes":["invalid-input-response"]}`)

	if err := tt.Check(t.Context(), "token-1"); !errors.Is(err, ErrFailed) {
		t.Errorf("Check = %v, want ErrFailed", err)
	}
}

func TestCheckRefusesAnEmptyTokenWithoutAsking(t *testing.T) {
	t.Parallel()
	tt, requests := newSiteverify(t, http.StatusOK, `{"success":true}`)

	if err := tt.Check(t.Context(), ""); !errors.Is(err, ErrFailed) {
		t.Errorf("Check(\"\") = %v, want ErrFailed", err)
	}
	if len(requests) != 0 {
		t.Errorf("siteverify was asked about an empty token")
	}
}

func TestCheckTellsAnOutageFromAFailure(t *testing.T) {
	t.Parallel()
	for name, reply := range map[string]struct {
		status int
		body   string
	}{
		"server error": {http.StatusInternalServerError, `{"success":false}`},
		"unreadable":   {http.StatusOK, `not json`},
	} {
		tt, _ := newSiteverify(t, reply.status, reply.body)
		if err := tt.Check(t.Context(), "token-1"); err == nil || errors.Is(err, ErrFailed) {
			t.Errorf("%s: Check = %v, want an error that isn't ErrFailed", name, err)
		}
	}
}

func TestCheckGivesUpOnASlowServer(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		srv.Close()
	})
	tt := NewTurnstile("secret-1")
	tt.url = srv.URL
	tt.timeout = 50 * time.Millisecond

	if err := tt.Check(t.Context(), "token-1"); err == nil || errors.Is(err, ErrFailed) {
		t.Errorf("Check = %v, want a timeout that isn't ErrFailed", err)
	}
}
