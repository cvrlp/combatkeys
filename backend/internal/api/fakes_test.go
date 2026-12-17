package api_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/captcha"
)

type fakeAccounts struct {
	mu      sync.Mutex
	users   map[string]account.Identity
	revoked []string
	deleted []string
	meet    *sync.WaitGroup

	failRevoke bool
	failDelete bool
}

var _ api.Accounts = (*fakeAccounts)(nil)

func newFakeAccounts(tokens ...string) *fakeAccounts {
	f := &fakeAccounts{users: map[string]account.Identity{}}
	for _, token := range tokens {
		f.users[token] = account.Identity{UID: "uid-" + token, Provider: "password", SignedInAt: time.Now()}
	}
	return f
}

func (f *fakeAccounts) signedIn(token, uid string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.users[token] = account.Identity{UID: uid, Provider: "password", SignedInAt: at}
}

func (f *fakeAccounts) Verify(_ context.Context, idToken string) (account.Identity, error) {
	if f.meet != nil {
		f.meet.Done()
		f.meet.Wait()
	}
	switch idToken {
	case "disabled":
		return account.Identity{}, account.ErrDisabled
	case "outage":
		return account.Identity{}, errors.New("firebase is down")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.users[idToken]
	if !ok {
		return account.Identity{}, account.ErrInvalidToken
	}
	return id, nil
}

func (f *fakeAccounts) RevokeSessions(_ context.Context, uid string) error {
	if f.failRevoke {
		return errors.New("firebase is down")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked = append(f.revoked, uid)
	return nil
}

func (f *fakeAccounts) revokedUIDs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.revoked)
}

func (f *fakeAccounts) deletedUIDs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.deleted)
}

func (f *fakeAccounts) DeleteUser(_ context.Context, uid string) error {
	if f.failDelete {
		return errors.New("firebase is down")
	}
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
