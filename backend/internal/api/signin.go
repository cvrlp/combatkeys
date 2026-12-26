package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const (
	guestResultWindow = time.Hour
	recentSignIn      = 5 * time.Minute
	firebaseTimeout   = 10 * time.Second
)

func (s *server) SignIn(w http.ResponseWriter, r *http.Request) {
	id, ok := s.verifyFirebase(w, r)
	if !ok {
		return
	}
	account, err := s.store.AccountByFirebaseUID(r.Context(), id.UID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, apigen.ErrorCodeNoAccount, "this sign-in has no account yet")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if account.BannedAt != nil {
		writeAccountBanned(w)
		return
	}
	offer, err := s.guestResultToOffer(r)
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	var offerID *uuid.UUID
	if offer != nil {
		offerID = &offer.ID
	}
	token, hash := player.NewSessionToken()
	if err := s.store.StartSession(r.Context(), account.ID, hash, s.cfg.Now().Add(player.SessionLifetime), offerID); err != nil {
		s.internalError(w, r, err)
		return
	}
	if old, ok := sessionHash(r); ok {
		if err := s.store.EndSession(r.Context(), old); err != nil {
			s.internalError(w, r, err)
			return
		}
	}

	signedIn := apigen.SignedIn{Player: toAPIPlayer(account)}
	if offer != nil {
		signedIn.GuestResult = new(toAPIResult(*offer))
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, signedIn)
}

func (s *server) guestResultToOffer(r *http.Request) (*store.Result, error) {
	current, err := s.currentPlayer(r)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil || current.Kind != store.KindGuest {
		return nil, err
	}
	last, err := s.store.LastGuestResult(r.Context(), current.ID, s.cfg.Now().Add(-guestResultWindow))
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &last, nil
}

func (s *server) SettleGuestResult(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requirePlayer(w, r); !ok {
		return
	}
	var body apigen.GuestResultChoice
	if !decodeJSON(w, r, &body) {
		return
	}
	hash, _ := sessionHash(r)
	err := s.store.SettleGuestResult(r.Context(), hash, body.Keep)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, apigen.ErrorCodeNoGuestResult, "this session has no guest result to keep or discard")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) SignOut(w http.ResponseWriter, r *http.Request) {
	if hash, ok := sessionHash(r); ok {
		if err := s.store.EndSession(r.Context(), hash); err != nil {
			s.internalError(w, r, err)
			return
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) SignOutEverywhere(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	if _, ok := s.requireRecentSignIn(w, r, p); !ok {
		return
	}
	if err := s.store.EndAllSessions(r.Context(), p.ID); err != nil {
		s.internalError(w, r, err)
		return
	}
	ctx, cancel := outlivingRequest(r)
	defer cancel()
	if err := s.cfg.Accounts.RevokeSessions(ctx, *p.FirebaseUID); err != nil {
		s.log.WarnContext(r.Context(), "signed out everywhere, but Firebase kept its sessions", "error", err, "player_id", p.ID, "request_id", requestIDFrom(r.Context()))
	}
	s.games.SignOut(p.ID)
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func outlivingRequest(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(r.Context()), firebaseTimeout)
}

func (s *server) requireRecentSignIn(w http.ResponseWriter, r *http.Request, p store.Player) (account.Identity, bool) {
	id, ok := s.requireOwnSignIn(w, r, p)
	if !ok {
		return account.Identity{}, false
	}
	if s.cfg.Now().Sub(id.SignedInAt) > recentSignIn {
		writeError(w, http.StatusUnauthorized, apigen.ErrorCodeSignInTooOld, "sign in again to do this")
		return account.Identity{}, false
	}
	return id, true
}

func (s *server) requireOwnSignIn(w http.ResponseWriter, r *http.Request, p store.Player) (account.Identity, bool) {
	if p.Kind != store.KindUser {
		writeError(w, http.StatusForbidden, apigen.ErrorCodeNotAnAccount, "only an account can do this")
		return account.Identity{}, false
	}
	id, ok := s.verifyFirebase(w, r)
	if !ok {
		return account.Identity{}, false
	}
	if p.FirebaseUID == nil || id.UID != *p.FirebaseUID {
		writeError(w, http.StatusForbidden, apigen.ErrorCodeWrongAccount, "the Firebase ID token belongs to another account")
		return account.Identity{}, false
	}
	return id, true
}
