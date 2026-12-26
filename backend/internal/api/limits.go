package api

import (
	"maps"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

type limit struct {
	atOnce int
	then   rate.Limit
}

var (
	making         = limit{atOnce: 60, then: rate.Every(3 * time.Second)}
	everythingElse = limit{atOnce: 120, then: 5}
	oneReceiver    = limit{atOnce: 3, then: rate.Every(10 * time.Minute)}
	everyReceiver  = limit{atOnce: 100, then: rate.Every(4 * time.Minute)}
)

const forgetAfter = 10 * time.Minute

func limitVisitors(visitor func(*http.Request) string, next http.Handler) http.Handler {
	if visitor == nil {
		return next
	}
	makers, others := newBuckets(making), newBuckets(everythingElse)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		b := others
		if makesSomething(r) {
			b = makers
		}
		if wait := b.take(visitor(r)); wait > 0 {
			writeTooMany(w, wait, "too many requests; wait a few seconds")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeTooMany(w http.ResponseWriter, wait time.Duration, message string) {
	w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
	writeError(w, http.StatusTooManyRequests, apigen.ErrorCodeTooManyRequests, message)
}

func makesSomething(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case "/v1/session", "/v1/account", "/v1/sign-in", "/v1/rooms", "/v1/quick-race",
		"/v1/password-reset", "/v1/me/verification-email", "/v1/me/email-change":
		return true
	}
	return false
}

type emailLimits struct {
	byReceiver *buckets
	all        *buckets
}

func newEmailLimits() *emailLimits {
	return &emailLimits{byReceiver: newBuckets(oneReceiver), all: newBuckets(everyReceiver)}
}

func (l *emailLimits) take(receivers ...string) (wait time.Duration, everyone bool) {
	for _, receiver := range receivers {
		if wait := l.byReceiver.take(strings.ToLower(receiver)); wait > 0 {
			return wait, false
		}
	}
	return l.all.take(""), true
}

type bucket struct {
	limiter *rate.Limiter
	used    time.Time
}

type buckets struct {
	limit       limit
	forgetAfter time.Duration
	mu          sync.Mutex
	byKey       map[string]*bucket
	cleaned     time.Time
}

func newBuckets(l limit) *buckets {
	fullAgain := time.Duration(float64(l.atOnce) / float64(l.then) * float64(time.Second))
	return &buckets{limit: l, forgetAfter: max(forgetAfter, fullAgain), byKey: map[string]*bucket{}, cleaned: time.Now()}
}

func (b *buckets) take(key string) (wait time.Duration) {
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()
	if now.Sub(b.cleaned) >= b.forgetAfter {
		maps.DeleteFunc(b.byKey, func(_ string, old *bucket) bool { return now.Sub(old.used) >= b.forgetAfter })
		b.cleaned = now
	}
	mine, ok := b.byKey[key]
	if !ok {
		mine = &bucket{limiter: rate.NewLimiter(b.limit.then, b.limit.atOnce)}
		b.byKey[key] = mine
	}
	mine.used = now
	turn := mine.limiter.ReserveN(now, 1)
	if wait = turn.DelayFrom(now); wait > 0 {
		turn.CancelAt(now)
	}
	return wait
}
