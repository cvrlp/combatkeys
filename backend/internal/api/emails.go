package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/mail"
)

const emailLinkPage = "/account/email"

type emailKind struct {
	mode  string
	write func(address, link string) (mail.Message, error)
}

var (
	confirmEmail  = emailKind{"verifyEmail", mail.ConfirmEmail}
	resetPassword = emailKind{"resetPassword", mail.ResetPassword}
	changeEmail   = emailKind{"verifyAndChangeEmail", mail.ChangeEmail}
)

func (s *server) SendPasswordReset(w http.ResponseWriter, r *http.Request) {
	var body apigen.PasswordReset
	if !s.canEmail(w) || !decodeJSON(w, r, &body) || !validEmail(w, body.Email) ||
		!s.passesBotCheck(w, r, body.CaptchaToken) || !s.mayEmail(w, r, body.Email) {
		return
	}
	ctx, cancel := outlivingRequest(r)
	defer cancel()
	code, err := s.cfg.Accounts.PasswordResetCode(ctx, body.Email)
	if errors.Is(err, account.ErrNoUser) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.sendEmail(w, r, resetPassword, body.Email, code, err)
}

func (s *server) SendVerificationEmail(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	id, ok := s.requireOwnSignIn(w, r, p)
	if !ok || !s.canEmail(w) || !validEmail(w, id.Email) || !s.mayEmail(w, r, id.Email) {
		return
	}
	ctx, cancel := outlivingRequest(r)
	defer cancel()
	code, err := s.cfg.Accounts.VerificationCode(ctx, id.Email)
	s.sendEmail(w, r, confirmEmail, id.Email, code, err)
}

func (s *server) SendEmailChange(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	id, ok := s.requireRecentSignIn(w, r, p)
	if !ok {
		return
	}
	var body apigen.EmailChange
	if !s.canEmail(w) || !decodeJSON(w, r, &body) || !validEmail(w, body.Email) || !s.mayEmail(w, r, body.Email, id.UID) {
		return
	}
	ctx, cancel := outlivingRequest(r)
	defer cancel()
	code, err := s.cfg.Accounts.EmailChangeCode(ctx, id.Email, body.Email)
	if errors.Is(err, account.ErrEmailTaken) {
		writeError(w, http.StatusConflict, apigen.ErrorCodeEmailTaken, "this email already has an account")
		return
	}
	s.sendEmail(w, r, changeEmail, body.Email, code, err)
}

func (s *server) sendEmail(w http.ResponseWriter, r *http.Request, kind emailKind, address, code string, err error) {
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	link := s.cfg.WebOrigin + emailLinkPage + "?" + url.Values{"mode": {kind.mode}, "oobCode": {code}}.Encode()
	message, err := kind.write(address, link)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if err := s.cfg.Mailer.Send(context.WithoutCancel(r.Context()), message); err != nil {
		s.log.ErrorContext(r.Context(), "an account email wasn't sent", "error", err, "request_id", requestIDFrom(r.Context()))
		writeEmailUnavailable(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) canEmail(w http.ResponseWriter) bool {
	if s.cfg.Mailer == nil {
		writeEmailUnavailable(w)
		return false
	}
	return true
}

func (s *server) mayEmail(w http.ResponseWriter, r *http.Request, receivers ...string) bool {
	wait, everyone := s.emails.take(receivers...)
	switch {
	case wait == 0:
		return true
	case everyone:
		s.log.ErrorContext(r.Context(), "no more account emails for now: the daily limit is near", "request_id", requestIDFrom(r.Context()))
		writeEmailUnavailable(w)
	default:
		writeTooMany(w, wait, "too many emails; wait a few minutes")
	}
	return false
}

func validEmail(w http.ResponseWriter, address string) bool {
	if mail.ValidAddress(address) {
		return true
	}
	writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidEmail, "that isn't an email address")
	return false
}

func writeEmailUnavailable(w http.ResponseWriter) {
	writeError(w, http.StatusServiceUnavailable, apigen.ErrorCodeEmailUnavailable, "emails can't be sent right now")
}
