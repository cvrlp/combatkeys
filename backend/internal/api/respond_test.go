package api_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

type failingAccounts struct {
	*fakeAccounts
	err error
}

func (f failingAccounts) Verify(context.Context, string) (account.Identity, error) {
	return account.Identity{}, f.err
}

func TestAVisitorWhoLeavesIsNotAnError(t *testing.T) {
	t.Parallel()
	st := store.New(storetest.NewDB(t))
	seedText(t, st)
	wrapped := fmt.Errorf("verify a sign-in token: %w", context.Canceled)
	flattened := fmt.Errorf("verify a sign-in token: %v", context.Canceled)

	for _, c := range []struct {
		name   string
		left   bool
		method string
		path   string
		err    error
		status int
	}{
		{"left while the database worked", true, http.MethodGet, "/v1/texts/random", nil, 499},
		{"left while Firebase worked", true, http.MethodPost, "/v1/sign-in", wrapped, 499},
		{"left, and Firebase's error hides why", true, http.MethodPost, "/v1/sign-in", flattened, 499},
		{"still here when something else was canceled", false, http.MethodPost, "/v1/sign-in", wrapped, http.StatusInternalServerError},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var logs bytes.Buffer
			log := slog.New(slog.NewJSONHandler(&logs, nil))
			cfg := withAccounts(newFakeAccounts())
			cfg.Accounts = failingAccounts{newFakeAccounts(), c.err}
			h := api.NewHandler(st, game.NewService(st, results.New(st), game.DefaultConfig(), slog.New(slog.DiscardHandler)), cfg, log)

			ctx, leave := context.WithCancel(t.Context())
			defer leave()
			if c.left {
				leave()
			}
			req := httptest.NewRequestWithContext(ctx, c.method, c.path, nil)
			req.Header.Set("Authorization", "Bearer ann")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != c.status {
				t.Errorf("status %d, want %d: %s", rec.Code, c.status, rec.Body)
			}
			if got := strings.Contains(logs.String(), `"level":"ERROR"`); got == c.left {
				t.Errorf("logged an error: %v, want %v:\n%s", got, !c.left, logs.String())
			}
			if !strings.Contains(logs.String(), "context canceled") {
				t.Errorf("the log doesn't keep the cause:\n%s", logs.String())
			}
		})
	}
}
