package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func (s *server) CreateSession(w http.ResponseWriter, r *http.Request) {
	p, err := s.currentPlayer(r)
	if err == nil {
		writeJSON(w, http.StatusOK, toAPIPlayer(p))
		return
	}
	if !errors.Is(err, store.ErrNotFound) {
		s.internalError(w, r, err)
		return
	}

	nickname, err := s.newGuestName(r.Context())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	token, hash := player.NewSessionToken()
	p, err = s.store.CreateGuest(r.Context(), nickname, hash, s.cfg.Now().Add(player.SessionLifetime))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusCreated, toAPIPlayer(p))
}

const guestNameDraws = 5

func (s *server) newGuestName(ctx context.Context) (string, error) {
	var name string
	for range guestNameDraws {
		name = s.cfg.NewNickname()
		taken, err := s.store.NameTaken(ctx, name)
		if err != nil || !taken {
			return name, err
		}
	}
	return name, nil
}

func sessionHash(r *http.Request) ([]byte, bool) {
	cookie, err := r.Cookie(player.SessionCookie)
	if err != nil {
		return nil, false
	}
	return player.HashToken(cookie.Value), true
}

func (s *server) currentPlayer(r *http.Request) (store.Player, error) {
	hash, ok := sessionHash(r)
	if !ok {
		return store.Player{}, store.ErrNotFound
	}
	return s.store.PlayerBySession(r.Context(), hash, s.cfg.Now())
}

func (s *server) requirePlayer(w http.ResponseWriter, r *http.Request) (store.Player, bool) {
	p, err := s.currentPlayer(r)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, apigen.ErrorCodeNoSession, "no valid session; call POST /v1/session first")
		return store.Player{}, false
	}
	if err != nil {
		s.internalError(w, r, err)
		return store.Player{}, false
	}
	return p, true
}

func (s *server) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, s.newSessionCookie(token, int(player.SessionLifetime/time.Second)))
}

func (s *server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, s.newSessionCookie("", -1))
}

func (s *server) newSessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     player.SessionCookie,
		Value:    value,
		Path:     "/",
		Domain:   s.cfg.CookieDomain,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}
