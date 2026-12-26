package api_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/mail"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func withEmails(accounts *fakeAccounts, mailer *fakeMailer) api.Config {
	cfg := withAccounts(accounts)
	cfg.Mailer = mailer
	return cfg
}

func post(t *testing.T, client *http.Client, url, token, body string) *http.Response {
	t.Helper()
	header := http.Header{}
	if token != "" {
		header.Set("Authorization", "Bearer "+token)
	}
	if body == "" {
		return doWith(t, client, http.MethodPost, url, header, nil)
	}
	header.Set("Content-Type", "application/json")
	return doWith(t, client, http.MethodPost, url, header, strings.NewReader(body))
}

func wantLink(t *testing.T, m mail.Message, mode, code string) {
	t.Helper()
	link := webOrigin + "/account/email?" + url.Values{"mode": {mode}, "oobCode": {code}}.Encode()
	if !strings.Contains(m.Text, link+"\n") {
		t.Errorf("the email has no link %s:\n%s", link, m.Text)
	}
}

func TestPasswordReset(t *testing.T) {
	t.Parallel()
	accounts, mailer := newFakeAccounts(), &fakeMailer{}
	srv, _, _ := newTestAPI(t, withEmails(accounts, mailer))

	res := post(t, srv.Client(), srv.URL+"/v1/password-reset", "", `{"email":"ann@example.com","captchaToken":"pass"}`)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d, want 204", res.StatusCode)
	}
	sent := mailer.messages()
	if len(sent) != 1 || sent[0].To != "ann@example.com" || sent[0].Subject != "Reset your CombatKeys password" {
		t.Fatalf("sent %+v, want one reset email to ann@example.com", sent)
	}
	wantLink(t, sent[0], "resetPassword", "code&1")
	if got := accounts.askedFor(); !slices.Equal(got, []string{"reset ann@example.com"}) {
		t.Errorf("asked Firebase for %q", got)
	}

	res = post(t, srv.Client(), srv.URL+"/v1/password-reset", "", `{"email":"nobody@example.com","captchaToken":"pass"}`)
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("an address without an account: status %d, want the same 204", res.StatusCode)
	}
	if got := mailer.messages(); len(got) != 1 {
		t.Errorf("%d emails sent, want still 1", len(got))
	}
}

func TestPasswordResetRefuses(t *testing.T) {
	t.Parallel()
	accounts, mailer := newFakeAccounts(), &fakeMailer{}
	srv, _, _ := newTestAPI(t, withEmails(accounts, mailer))
	for name, c := range map[string]struct {
		body   string
		status int
		code   apigen.ErrorCode
	}{
		"not an address":      {`{"email":"ann","captchaToken":"pass"}`, http.StatusBadRequest, apigen.ErrorCodeInvalidEmail},
		"two addresses":       {`{"email":"ann@example.com, bob@example.com","captchaToken":"pass"}`, http.StatusBadRequest, apigen.ErrorCodeInvalidEmail},
		"the bot check fails": {`{"email":"ann@example.com","captchaToken":"fail"}`, http.StatusBadRequest, apigen.ErrorCodeCaptchaFailed},
		"no body":             {`{}{}`, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest},
		"Firebase is down":    {`{"email":"outage@example.com","captchaToken":"pass"}`, http.StatusInternalServerError, apigen.ErrorCodeInternal},
	} {
		t.Run(name, func(t *testing.T) {
			wantError(t, post(t, srv.Client(), srv.URL+"/v1/password-reset", "", c.body), c.status, c.code)
		})
	}
	if sent := mailer.messages(); len(sent) != 0 {
		t.Errorf("sent %+v, want nothing", sent)
	}
}

func TestVerificationEmail(t *testing.T) {
	t.Parallel()
	accounts, mailer := newFakeAccounts("ann", "bob", "nomail"), &fakeMailer{}
	srv, _, _ := newTestAPI(t, withEmails(accounts, mailer))
	ann := newAccount(t, srv, "ann", "Ann")
	path := srv.URL + "/v1/me/verification-email"

	if res := post(t, ann, path, "ann", ""); res.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d, want 204", res.StatusCode)
	}
	sent := mailer.messages()
	if len(sent) != 1 || sent[0].To != "ann@example.com" || sent[0].Subject != "Confirm your email for CombatKeys" {
		t.Fatalf("sent %+v, want one email to ann@example.com", sent)
	}
	wantLink(t, sent[0], "verifyEmail", "code&1")

	wantError(t, post(t, srv.Client(), path, "ann", ""), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
	wantError(t, post(t, newGuest(t, srv), path, "ann", ""), http.StatusForbidden, apigen.ErrorCodeNotAnAccount)
	wantError(t, post(t, ann, path, "bob", ""), http.StatusForbidden, apigen.ErrorCodeWrongAccount)
	wantError(t, post(t, ann, path, "", ""), http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken)

	noMail := newAccount(t, srv, "nomail", "NoMail")
	accounts.withoutEmail("nomail")
	wantError(t, post(t, noMail, path, "nomail", ""), http.StatusBadRequest, apigen.ErrorCodeInvalidEmail)
	if got := mailer.messages(); len(got) != 1 {
		t.Errorf("%d emails sent, want still 1", len(got))
	}
}

func TestEmailChange(t *testing.T) {
	t.Parallel()
	accounts, mailer := newFakeAccounts("ann", "bob"), &fakeMailer{}
	srv, _, _ := newTestAPI(t, withEmails(accounts, mailer))
	ann := newAccount(t, srv, "ann", "Ann")
	path := srv.URL + "/v1/me/email-change"

	if res := post(t, ann, path, "ann", `{"email":"new@example.com"}`); res.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d, want 204", res.StatusCode)
	}
	sent := mailer.messages()
	if len(sent) != 1 || sent[0].To != "new@example.com" || sent[0].Subject != "Confirm your new email for CombatKeys" {
		t.Fatalf("sent %+v, want one email to the new address", sent)
	}
	wantLink(t, sent[0], "verifyAndChangeEmail", "code&1")
	if got := accounts.askedFor(); !slices.Equal(got, []string{"change ann@example.com to new@example.com"}) {
		t.Errorf("asked Firebase for %q", got)
	}

	wantError(t, post(t, ann, path, "ann", `{"email":"taken@example.com"}`), http.StatusConflict, apigen.ErrorCodeEmailTaken)
	wantError(t, post(t, ann, path, "ann", `{"email":"new"}`), http.StatusBadRequest, apigen.ErrorCodeInvalidEmail)
	wantError(t, post(t, ann, path, "bob", `{"email":"new@example.com"}`), http.StatusForbidden, apigen.ErrorCodeWrongAccount)
	wantError(t, post(t, newGuest(t, srv), path, "ann", `{"email":"new@example.com"}`), http.StatusForbidden, apigen.ErrorCodeNotAnAccount)
	accounts.signedIn("old", "uid-ann", time.Now().Add(-6*time.Minute))
	wantError(t, post(t, ann, path, "old", `{"email":"new@example.com"}`), http.StatusUnauthorized, apigen.ErrorCodeSignInTooOld)
	if got := mailer.messages(); len(got) != 1 {
		t.Errorf("%d emails sent, want still 1", len(got))
	}
}

func TestOneAccountCannotEmailManyPeople(t *testing.T) {
	t.Parallel()
	accounts, mailer := newFakeAccounts("ann"), &fakeMailer{}
	srv, _, _ := newTestAPI(t, withEmails(accounts, mailer))
	ann := newAccount(t, srv, "ann", "Ann")

	for _, name := range []string{"one", "two", "three"} {
		if res := post(t, ann, srv.URL+"/v1/me/email-change", "ann", `{"email":"`+name+`@example.com"}`); res.StatusCode != http.StatusNoContent {
			t.Fatalf("%s: status %d, want 204", name, res.StatusCode)
		}
	}
	res := post(t, ann, srv.URL+"/v1/me/email-change", "ann", `{"email":"four@example.com"}`)
	wantError(t, res, http.StatusTooManyRequests, apigen.ErrorCodeTooManyRequests)
	if got := mailer.messages(); len(got) != 3 {
		t.Errorf("%d emails sent, want 3", len(got))
	}
}

func TestOneAddressGetsOnlyAFewEmails(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"ann@example.com", "nobody@example.com"} {
		mailer := &fakeMailer{}
		srv, _, _ := newTestAPI(t, withEmails(newFakeAccounts(), mailer))
		ask := func() *http.Response {
			return post(t, srv.Client(), srv.URL+"/v1/password-reset", "", `{"email":"`+address+`","captchaToken":"pass"}`)
		}
		for i := range 3 {
			if res := ask(); res.StatusCode != http.StatusNoContent {
				t.Fatalf("%s, request %d: status %d, want 204", address, i+1, res.StatusCode)
			}
		}
		res := ask()
		if wait := res.Header.Get("Retry-After"); wait == "" || wait == "0" {
			t.Errorf("%s: Retry-After %q, want seconds", address, wait)
		}
		wantError(t, res, http.StatusTooManyRequests, apigen.ErrorCodeTooManyRequests)
	}
}

func TestEmailsThatCannotBeSent(t *testing.T) {
	t.Parallel()
	for name, mailer := range map[string]api.Mailer{"no mail server": nil, "the mail server is down": &fakeMailer{fail: true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cfg := withAccounts(newFakeAccounts("ann"))
			cfg.Mailer = mailer
			srv, _, _ := newTestAPI(t, cfg)
			ann := newAccount(t, srv, "ann", "Ann")
			for path, body := range map[string]string{
				"/v1/password-reset":        `{"email":"ann@example.com","captchaToken":"pass"}`,
				"/v1/me/verification-email": "",
				"/v1/me/email-change":       `{"email":"new@example.com"}`,
			} {
				wantError(t, post(t, ann, srv.URL+path, "ann", body), http.StatusServiceUnavailable, apigen.ErrorCodeEmailUnavailable)
			}
		})
	}
}

func TestTheEmailIsSentEvenIfTheVisitorLeaves(t *testing.T) {
	t.Parallel()
	st := store.New(storetest.NewDB(t))
	accounts, mailer := newFakeAccounts("ann"), &fakeMailer{}
	cfg := withEmails(accounts, mailer)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	cfg.Captcha = leavingCaptcha{leave: leave}
	games := game.NewService(st, results.New(st), game.DefaultConfig(), slog.New(slog.DiscardHandler))
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/password-reset", strings.NewReader(`{"email":"ann@example.com","captchaToken":"pass"}`))
	req.Header.Set("Content-Type", "application/json")

	api.NewHandler(st, games, cfg, slog.New(slog.DiscardHandler)).ServeHTTP(httptest.NewRecorder(), req)

	if got := mailer.messages(); len(got) != 1 {
		t.Errorf("%d emails sent, want 1", len(got))
	}
}

type leavingCaptcha struct{ leave func() }

func (l leavingCaptcha) Check(context.Context, string) error {
	l.leave()
	return nil
}
