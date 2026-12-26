package api_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/captcha"
	"github.com/cvrlp/combatkeys/backend/internal/mail"
)

type fakeAccounts struct {
	mu      sync.Mutex
	users   map[string]account.Identity
	revoked []string
	deleted []string
	asked   []string
	meet    *sync.WaitGroup

	failRevoke bool
	failDelete bool
}

var _ api.Accounts = (*fakeAccounts)(nil)

func newFakeAccounts(tokens ...string) *fakeAccounts {
	f := &fakeAccounts{users: map[string]account.Identity{}}
	for _, token := range tokens {
		f.users[token] = account.Identity{UID: "uid-" + token, Email: token + "@example.com", Provider: "password", SignedInAt: time.Now()}
	}
	return f
}

func (f *fakeAccounts) signedIn(token, uid string, at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.users[token] = account.Identity{UID: uid, Email: token + "@example.com", Provider: "password", SignedInAt: at}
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

func (f *fakeAccounts) VerificationCode(ctx context.Context, email string) (string, error) {
	return f.emailCode(ctx, "verify "+email, email)
}

func (f *fakeAccounts) PasswordResetCode(ctx context.Context, email string) (string, error) {
	return f.emailCode(ctx, "reset "+email, email)
}

func (f *fakeAccounts) EmailChangeCode(ctx context.Context, email, newEmail string) (string, error) {
	return f.emailCode(ctx, "change "+email+" to "+newEmail, newEmail)
}

func (f *fakeAccounts) emailCode(ctx context.Context, request, email string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, request)
	switch email {
	case "nobody@example.com":
		return "", account.ErrNoUser
	case "taken@example.com":
		return "", account.ErrEmailTaken
	case "outage@example.com":
		return "", errors.New("firebase is down")
	}
	return "code&" + strconv.Itoa(len(f.asked)), nil
}

func (f *fakeAccounts) askedFor() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.asked)
}

type fakeMailer struct {
	mu   sync.Mutex
	sent []mail.Message
	fail bool
}

var _ api.Mailer = (*fakeMailer)(nil)

func (f *fakeMailer) Send(ctx context.Context, m mail.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if f.fail {
		return errors.New("the mail server is down")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeMailer) messages() []mail.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.sent)
}

type fakeCaptcha struct{}

var _ api.Captcha = fakeCaptcha{}

func (fakeCaptcha) Check(_ context.Context, token string) error {
	if token == "fail" {
		return captcha.ErrFailed
	}
	return nil
}

func (f *fakeAccounts) withoutEmail(token string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id := f.users[token]
	id.Email = ""
	f.users[token] = id
}
