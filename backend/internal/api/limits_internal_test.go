package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func limited() http.Handler {
	fine := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	cfg := Config{WebOrigin: "https://site.test", Visitor: func(r *http.Request) string { return r.Header.Get("From") }}
	return withMiddleware(fine, cfg, slog.New(slog.DiscardHandler))
}

func ask(h http.Handler, visitor, method, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.Header.Set("From", visitor)
	r.Header.Set("Origin", "https://site.test")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func passes(h http.Handler, visitor, method, path string) (n int, refused *httptest.ResponseRecorder) {
	for ; n < 1000; n++ {
		if rec := ask(h, visitor, method, path); rec.Code != http.StatusNoContent {
			return n, rec
		}
	}
	return n, nil
}

func TestMakingThingsIsLimited(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/v1/session", "/v1/account", "/v1/sign-in", "/v1/rooms", "/v1/quick-race", "/v1/password-reset", "/v1/me/verification-email", "/v1/me/email-change"} {
		synctest.Test(t, func(t *testing.T) {
			h := limited()
			n, refused := passes(h, "ann", http.MethodPost, path)
			if n != 60 {
				t.Fatalf("%s: %d requests passed at once, want 60", path, n)
			}
			var body apigen.Error
			if err := json.Unmarshal(refused.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if refused.Code != http.StatusTooManyRequests || body.Code != apigen.ErrorCodeTooManyRequests {
				t.Errorf("%s: refused with %d %q, want 429 too_many_requests", path, refused.Code, body.Code)
			}
			if got := refused.Header().Get("Retry-After"); got != "3" {
				t.Errorf("%s: Retry-After %q, want 3", path, got)
			}
			if got := refused.Header().Get("Access-Control-Allow-Origin"); got != "https://site.test" {
				t.Errorf("%s: the site can't read the refusal: Allow-Origin %q", path, got)
			}
			time.Sleep(3 * time.Second)
			if n, _ := passes(h, "ann", http.MethodPost, path); n != 1 {
				t.Errorf("%s: %d more passed after 3 s, want 1", path, n)
			}
		})
	}
}

func TestMakingThingsSharesOneLimit(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		h := limited()
		passes(h, "ann", http.MethodPost, "/v1/session")
		if n, _ := passes(h, "ann", http.MethodPost, "/v1/rooms"); n != 0 {
			t.Errorf("%d rooms after the sessions ran out, want 0", n)
		}
		if n, _ := passes(h, "ann", http.MethodGet, "/v1/me"); n != 120 {
			t.Errorf("%d other requests passed, want all 120", n)
		}
	})
}

func TestEverythingElseIsLimited(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ method, path string }{
		{http.MethodGet, "/v1/ws"},
		{http.MethodGet, "/v1/leaderboards/time/60"},
		{http.MethodPost, "/v1/results"},
		{http.MethodGet, "/v1/rooms/ABCDEF"},
		{http.MethodGet, "/v1/session"},
	} {
		synctest.Test(t, func(t *testing.T) {
			h := limited()
			n, refused := passes(h, "ann", test.method, test.path)
			if n != 120 {
				t.Fatalf("%s %s: %d passed at once, want 120", test.method, test.path, n)
			}
			if got := refused.Header().Get("Retry-After"); got != "1" {
				t.Errorf("%s %s: Retry-After %q, want 1", test.method, test.path, got)
			}
			time.Sleep(time.Second)
			if n, _ := passes(h, "ann", test.method, test.path); n != 5 {
				t.Errorf("%s %s: %d more passed after 1 s, want 5", test.method, test.path, n)
			}
		})
	}
}

func TestOneVisitorNeverBlocksAnother(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		h := limited()
		passes(h, "ann", http.MethodPost, "/v1/session")
		if n, _ := passes(h, "bob", http.MethodPost, "/v1/session"); n != 60 {
			t.Errorf("bob got %d, want 60", n)
		}
	})
}

func TestHealthChecksAreNeverLimited(t *testing.T) {
	t.Parallel()
	h := limited()
	for _, path := range []string{"/healthz", "/readyz"} {
		if n, _ := passes(h, "fly", http.MethodGet, path); n != 1000 {
			t.Errorf("%s: refused after %d", path, n)
		}
	}
}

func TestNoLimitsWithoutVisitors(t *testing.T) {
	t.Parallel()
	fine := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h := withMiddleware(fine, Config{}, slog.New(slog.DiscardHandler))
	if n, _ := passes(h, "ann", http.MethodPost, "/v1/session"); n != 1000 {
		t.Errorf("refused after %d in development", n)
	}
}

func TestUnusedBucketsAreRemoved(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		b := newBuckets(making)
		for i := range 500 {
			b.take(fmt.Sprint(i))
		}
		time.Sleep(6 * time.Minute)
		b.take("still here")
		time.Sleep(6 * time.Minute)
		b.take("new")
		if len(b.byKey) != 2 {
			t.Errorf("%d buckets kept, want only the 2 used in the last 10 minutes", len(b.byKey))
		}
	})
}

func TestEmailsToOneAddressAreLimited(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		limits := newEmailLimits()
		send := func(address string) int {
			n := 0
			for wait, _ := limits.take(address); wait == 0 && n < 1000; wait, _ = limits.take(address) {
				n++
			}
			return n
		}
		if n := send("ann@example.com"); n != 3 {
			t.Errorf("%d emails at once, want 3", n)
		}
		if n := send("Ann@Example.com"); n != 0 {
			t.Errorf("%d more with other capitals, want 0", n)
		}
		if n := send("bob@example.com"); n != 3 {
			t.Errorf("bob got %d, want 3", n)
		}
		time.Sleep(11 * time.Minute)
		if n := send("ann@example.com"); n != 1 {
			t.Errorf("%d more after 11 minutes, want 1", n)
		}
	})
}

func TestAllEmailsStayUnderTheMailboxLimit(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		limits := newEmailLimits()
		sent, asked := 0, 0
		var last bool
		for range 24 * 60 {
			for range 5 {
				asked++
				var wait time.Duration
				if wait, last = limits.take(fmt.Sprint(asked)); wait == 0 {
					sent++
				}
			}
			time.Sleep(time.Minute)
		}
		if sent < 400 || sent > 480 {
			t.Errorf("%d emails in a day, want 400 to 480, because Gmail stops at 500", sent)
		}
		if !last {
			t.Error("the refusal doesn't say that every email is held back")
		}
	})
}

func TestTheEmailLimitSurvivesAQuietHour(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		limits := newEmailLimits()
		for i := range 100 {
			limits.take(fmt.Sprint("first", i))
		}
		time.Sleep(time.Hour)
		sent := 0
		for i := range 100 {
			if wait, _ := limits.take(fmt.Sprint("second", i)); wait == 0 {
				sent++
			}
		}
		if sent != 15 {
			t.Errorf("%d emails after a quiet hour, want 15", sent)
		}
	})
}
