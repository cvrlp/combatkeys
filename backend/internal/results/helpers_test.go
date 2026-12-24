package results_test

import (
	"math"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

var fox = content.Text{ID: "fox", Body: "the quick brown fox", Source: "Test", License: "original"}

var (
	personGaps = []int64{45, 80, 60, 120, 55, 95, 70}
	evenGaps   = []int64{100}
	burstGaps  = []int64{5}
)

func setUp(t *testing.T) (*results.Service, *store.Store, *pgxpool.Pool) {
	t.Helper()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	if err := st.SyncTexts(t.Context(), []content.Text{fox}); err != nil {
		t.Fatal(err)
	}
	return results.New(st), st, pool
}

func newGuest(t *testing.T, st *store.Store) store.Player {
	t.Helper()
	_, hash := player.NewSessionToken()
	p, err := st.CreateGuest(t.Context(), "SwiftKnight42", hash, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func signUp(t *testing.T, st *store.Store, guest store.Player, name string) store.Player {
	t.Helper()
	_, hash := player.NewSessionToken()
	p, err := st.CreateAccount(t.Context(), guest.ID, store.NewAccount{
		FirebaseUID: "uid-" + name,
		Username:    name,
		TokenHash:   hash,
		ExpiresAt:   time.Now().Add(time.Hour),
		SignedUpAt:  time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func newAccount(t *testing.T, st *store.Store, name string) store.Player {
	t.Helper()
	return signUp(t, st, newGuest(t, st), name)
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func typed(body string, gapMs int64) []engine.Keystroke {
	keys := make([]engine.Keystroke, len(body))
	for i := range keys {
		keys[i] = engine.Keystroke{Key: body[i : i+1], T: int64(i) * gapMs}
	}
	return keys
}

func keysWithGaps(gaps []int64) []engine.Keystroke {
	keys := []engine.Keystroke{{Key: "a", T: 0}}
	for i := range 59 {
		keys = append(keys, engine.Keystroke{Key: "a", T: keys[i].T + gaps[i%len(gaps)]})
	}
	return keys
}

func onlyResult(t *testing.T, st *store.Store, playerID uuid.UUID) store.Result {
	t.Helper()
	found, err := st.ResultsByPlayer(t.Context(), playerID, store.ResultFilter{Limit: 2})
	if err != nil || len(found) != 1 {
		t.Fatalf("results %v, %v; want exactly one", found, err)
	}
	return found[0]
}

func wantChecks(t *testing.T, res store.Result, consistency float64, verdict string) {
	t.Helper()
	if res.Consistency == nil || math.Abs(*res.Consistency-consistency) > 0.01 {
		t.Errorf("consistency %v, want %.2f", show(res.Consistency), consistency)
	}
	if res.CheatCheck == nil || *res.CheatCheck != verdict {
		t.Errorf("cheat check %v, want %s", show(res.CheatCheck), verdict)
	}
}

func show[T any](v *T) any {
	if v == nil {
		return "none"
	}
	return *v
}
