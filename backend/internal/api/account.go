package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/captcha"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func (s *server) CreateAccount(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	if p.Kind != store.KindGuest {
		writeError(w, http.StatusConflict, apigen.ErrorCodeAlreadySignedIn, "this session already belongs to an account")
		return
	}
	var body apigen.NewAccount
	if !decodeJSON(w, r, &body) || !validUsername(w, body.Username) {
		return
	}
	if !s.passesBotCheck(w, r, body.CaptchaToken) {
		return
	}
	id, ok := s.verifyFirebase(w, r)
	if !ok {
		return
	}

	token, hash := player.NewSessionToken()
	created, err := s.store.CreateAccount(r.Context(), p.ID, store.NewAccount{
		FirebaseUID: id.UID,
		Username:    body.Username,
		TokenHash:   hash,
		ExpiresAt:   s.cfg.Now().Add(player.SessionLifetime),
		SignedUpAt:  s.cfg.Now(),
	})
	switch {
	case errors.Is(err, store.ErrNameTaken):
		writeError(w, http.StatusConflict, apigen.ErrorCodeNameTaken, "an account already has this name")
		return
	case errors.Is(err, store.ErrAccountExists):
		writeError(w, http.StatusConflict, apigen.ErrorCodeAccountExists, "this sign-in already has an account; sign in instead")
		return
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnauthorized, apigen.ErrorCodeNoSession, "the guest session ended during the sign-up")
		return
	case err != nil:
		s.internalError(w, r, err)
		return
	}
	s.games.Rename(created.ID, created.Nickname)
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusCreated, toAPIPlayer(created))
}

func (s *server) passesBotCheck(w http.ResponseWriter, r *http.Request, token string) bool {
	err := s.cfg.Captcha.Check(r.Context(), token)
	switch {
	case errors.Is(err, captcha.ErrFailed):
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeCaptchaFailed, "the bot check failed")
	case err != nil:
		s.internalError(w, r, err)
	}
	return err == nil
}

func (s *server) CheckUsername(w http.ResponseWriter, r *http.Request, name string) {
	problem, err := s.usernameProblem(r.Context(), name)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, apigen.UsernameCheck{Available: problem == nil, Problem: problem})
}

func (s *server) usernameProblem(ctx context.Context, name string) (*apigen.UsernameCheckProblem, error) {
	problem := func(p apigen.UsernameCheckProblem) *apigen.UsernameCheckProblem { return &p }
	err := player.ValidateUsername(name)
	switch {
	case errors.Is(err, player.ErrNameNotAllowed):
		return problem(apigen.UsernameCheckProblemNotAllowed), nil
	case err != nil:
		return problem(apigen.UsernameCheckProblemInvalid), nil
	}
	taken, err := s.store.NameTaken(ctx, name)
	if err != nil || !taken {
		return nil, err
	}
	return problem(apigen.UsernameCheckProblemTaken), nil
}

func validUsername(w http.ResponseWriter, name string) bool {
	err := player.ValidateUsername(name)
	switch {
	case errors.Is(err, player.ErrNameNotAllowed):
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeNameNotAllowed, err.Error())
	case err != nil:
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidUsername, err.Error())
	}
	return err == nil
}

func writeAccountBanned(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, apigen.ErrorCodeAccountBanned, "this account has been banned")
}

func (s *server) verifyFirebase(w http.ResponseWriter, r *http.Request) (account.Identity, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found || token == "" {
		writeError(w, http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken, "the Authorization header needs a Firebase ID token")
		return account.Identity{}, false
	}
	id, err := s.cfg.Accounts.Verify(r.Context(), token)
	switch {
	case errors.Is(err, account.ErrDisabled):
		writeAccountBanned(w)
		return account.Identity{}, false
	case errors.Is(err, account.ErrInvalidToken):
		writeError(w, http.StatusUnauthorized, apigen.ErrorCodeInvalidFirebaseToken, "the Firebase ID token is invalid, expired or revoked")
		return account.Identity{}, false
	case err != nil:
		s.internalError(w, r, err)
		return account.Identity{}, false
	}
	return id, true
}
