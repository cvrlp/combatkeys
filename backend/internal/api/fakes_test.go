package api_test

import (
	"context"
	"sync"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/captcha"
)

type fakeAccounts struct {
	mu      sync.Mutex
	users   map[string]account.Identity
	revoked []string
	deleted []string
}

var _ api.Accounts = (*fakeAccounts)(nil)

func (f *fakeAccounts) Verify(_ context.Context, idToken string) (account.Identity, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.users[idToken]
	if !ok {
		return account.Identity{}, account.ErrInvalidToken
	}
	return id, nil
}

func (f *fakeAccounts) RevokeSessions(_ context.Context, uid string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked = append(f.revoked, uid)
	return nil
}

func (f *fakeAccounts) DeleteUser(_ context.Context, uid string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, uid)
	return nil
}

type fakeCaptcha struct{}

var _ api.Captcha = fakeCaptcha{}

func (fakeCaptcha) Check(_ context.Context, token string) error {
	if token == "fail" {
		return captcha.ErrFailed
	}
	return nil
}
