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
			w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
			writeError(w, http.StatusTooManyRequests, apigen.ErrorCodeTooManyRequests, "too many requests; wait a few seconds")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func makesSomething(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case "/v1/session", "/v1/account", "/v1/sign-in", "/v1/rooms", "/v1/quick-race":
		return true
	}
	return false
}

type bucket struct {
	limiter *rate.Limiter
	used    time.Time
}

type buckets struct {
	limit     limit
	mu        sync.Mutex
	byVisitor map[string]*bucket
	cleaned   time.Time
}

func newBuckets(l limit) *buckets {
	return &buckets{limit: l, byVisitor: map[string]*bucket{}, cleaned: time.Now()}
}

func (b *buckets) take(visitor string) (wait time.Duration) {
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()
	if now.Sub(b.cleaned) >= forgetAfter {
		maps.DeleteFunc(b.byVisitor, func(_ string, old *bucket) bool { return now.Sub(old.used) >= forgetAfter })
		b.cleaned = now
	}
	mine, ok := b.byVisitor[visitor]
	if !ok {
		mine = &bucket{limiter: rate.NewLimiter(b.limit.then, b.limit.atOnce)}
		b.byVisitor[visitor] = mine
	}
	mine.used = now
	turn := mine.limiter.ReserveN(now, 1)
	if wait = turn.DelayFrom(now); wait > 0 {
		turn.CancelAt(now)
	}
	return wait
}
