package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

type leavingAccounts struct {
	*fakeAccounts
	leave   func()
	bounded bool
}

func (l *leavingAccounts) DeleteUser(ctx context.Context, uid string) error {
	if err := l.leaveDuring(ctx); err != nil {
		return err
	}
	return l.fakeAccounts.DeleteUser(ctx, uid)
}

func (l *leavingAccounts) RevokeSessions(ctx context.Context, uid string) error {
	if err := l.leaveDuring(ctx); err != nil {
		return err
	}
	return l.fakeAccounts.RevokeSessions(ctx, uid)
}

func (l *leavingAccounts) leaveDuring(ctx context.Context) error {
	l.leave()
	_, l.bounded = ctx.Deadline()
	return ctx.Err()
}

func TestFirebaseIsToldEvenIfTheVisitorLeaves(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		method string
		path   string
		told   func(*fakeAccounts) []string
	}{
		{"deleting the account", http.MethodDelete, "/v1/me", (*fakeAccounts).deletedUIDs},
		{"signing out everywhere", http.MethodPost, "/v1/me/sign-out-everywhere", (*fakeAccounts).revokedUIDs},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			st := store.New(storetest.NewDB(t))
			accounts := &leavingAccounts{fakeAccounts: newFakeAccounts("ann")}
			cfg := withAccounts(accounts.fakeAccounts)
			cfg.Accounts = accounts
			srv := newTestServer(t, st, cfg)
			cookie := cookieIn(t, srv, newAccount(t, srv, "ann", "Ann"))

			ctx, leave := context.WithCancel(t.Context())
			defer leave()
			accounts.leave = leave
			req := httptest.NewRequestWithContext(ctx, c.method, c.path, nil)
			req.Header.Set("Cookie", cookie.Get("Cookie"))
			req.Header.Set("Authorization", "Bearer ann")
			games := game.NewService(st, results.New(st), game.DefaultConfig(), slog.New(slog.DiscardHandler))
			rec := httptest.NewRecorder()
			api.NewHandler(st, games, cfg, slog.New(slog.DiscardHandler)).ServeHTTP(rec, req)

			if rec.Code != http.StatusNoContent {
				t.Fatalf("status %d, want 204: %s", rec.Code, rec.Body)
			}
			if got := c.told(accounts.fakeAccounts); !slices.Equal(got, []string{"uid-ann"}) {
				t.Errorf("Firebase was told about %v, want uid-ann", got)
			}
			if !accounts.bounded {
				t.Error("the call to Firebase has no time limit")
			}
		})
	}
}
