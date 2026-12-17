package api

import (
	"errors"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func (s *server) GetMe(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, toAPIPlayer(p))
}

func (s *server) UpdateMe(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	var body apigen.UpdateMe
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.Nickname != nil {
		if err := player.ValidateNickname(*body.Nickname); errors.Is(err, player.ErrNameNotAllowed) {
			writeError(w, http.StatusBadRequest, apigen.ErrorCodeNameNotAllowed, err.Error())
			return
		} else if err != nil {
			writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidNickname, err.Error())
			return
		}
		taken, err := s.store.NameTaken(r.Context(), *body.Nickname)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		if taken {
			writeError(w, http.StatusConflict, apigen.ErrorCodeNameTaken, "an account already has this name")
			return
		}
	}
	updated, err := s.store.UpdatePlayer(r.Context(), p.ID, store.PlayerUpdate{
		Nickname:     body.Nickname,
		GhostConsent: body.GhostConsent,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if body.Nickname != nil {
		s.games.Rename(updated.ID, updated.Nickname)
	}
	writeJSON(w, http.StatusOK, toAPIPlayer(updated))
}

func (s *server) DeleteMe(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	if err := s.store.DeletePlayer(r.Context(), p.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
		s.internalError(w, r, err)
		return
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func toAPIPlayer(p store.Player) apigen.Player {
	return apigen.Player{
		ID:            p.ID,
		Nickname:      p.Nickname,
		Kind:          apigen.PlayerKind(p.Kind),
		GhostConsent:  p.GhostConsent,
		CreatedAt:     p.CreatedAt,
		NameChangedAt: p.NameChangedAt,
	}
}
