package admin

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

type Accounts interface {
	SetDisabled(ctx context.Context, uid string, disabled bool) error
	RevokeSessions(ctx context.Context, uid string) error
}

type Admin struct {
	store    *store.Store
	results  *results.Service
	accounts Accounts
	now      func() time.Time
}

func New(st *store.Store, accounts Accounts, now func() time.Time) *Admin {
	return &Admin{store: st, results: results.New(st), accounts: accounts, now: now}
}

func (a *Admin) Ban(ctx context.Context, username string) error {
	p, err := a.store.BanAccount(ctx, username, a.now())
	if err != nil {
		return accountError(username, err)
	}
	if err := a.accounts.SetDisabled(ctx, *p.FirebaseUID, true); err != nil {
		return firebaseError("ban", err)
	}
	if err := a.accounts.RevokeSessions(ctx, *p.FirebaseUID); err != nil {
		return firebaseError("ban", err)
	}
	return nil
}

func (a *Admin) Unban(ctx context.Context, username string) error {
	p, err := a.store.UnbanAccount(ctx, username)
	if err != nil {
		return accountError(username, err)
	}
	if err := a.accounts.SetDisabled(ctx, *p.FirebaseUID, false); err != nil {
		return firebaseError("unban", err)
	}
	return nil
}

func (a *Admin) RemoveResult(ctx context.Context, id uuid.UUID) error {
	return resultError(id, a.store.SetResultRemoved(ctx, id, new(a.now())))
}

func (a *Admin) RestoreResult(ctx context.Context, id uuid.UUID) error {
	return resultError(id, a.store.SetResultRemoved(ctx, id, nil))
}

func (a *Admin) ClearDetails(ctx context.Context, username string) error {
	return accountError(username, a.store.ClearDetails(ctx, username))
}

func (a *Admin) Recent(ctx context.Context, limit int) ([]store.RecentEntry, error) {
	return a.store.RecentEntries(ctx, limit)
}

func (a *Admin) Rescore(ctx context.Context) (int, error) {
	return a.results.Rescore(ctx)
}

func accountError(username string, err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no account is named %q: %w", username, err)
	}
	return err
}

func resultError(id uuid.UUID, err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no result has the ID %s: %w", id, err)
	}
	return err
}

func firebaseError(action string, err error) error {
	return fmt.Errorf("the %s is saved, but Firebase doesn't know about it yet, so run the same command again: %w", action, err)
}
