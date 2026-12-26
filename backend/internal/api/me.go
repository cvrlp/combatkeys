package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const nameChangeGap = 30 * 24 * time.Hour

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
	if body.HiddenFromLeaderboards != nil && p.Kind != store.KindUser {
		writeError(w, http.StatusForbidden, apigen.ErrorCodeNotAnAccount, "only an account can do this")
		return
	}
	if body.Nickname != nil && *body.Nickname == p.Nickname {
		body.Nickname = nil
	}

	update := store.PlayerUpdate{GhostConsent: body.GhostConsent, HiddenFromLeaderboards: body.HiddenFromLeaderboards}
	if body.Nickname != nil {
		if p.Kind == store.KindUser {
			p, ok = s.renameAccount(w, r, p, *body.Nickname)
		} else {
			ok = s.checkGuestName(w, r, *body.Nickname)
			update.Nickname = body.Nickname
		}
		if !ok {
			return
		}
	}
	updated, err := s.store.UpdatePlayer(r.Context(), p.ID, update)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	if body.Nickname != nil {
		s.games.Rename(updated.ID, updated.Nickname)
	}
	writeJSON(w, http.StatusOK, toAPIPlayer(updated))
}

func (s *server) checkGuestName(w http.ResponseWriter, r *http.Request, name string) bool {
	if err := player.ValidateNickname(name); errors.Is(err, player.ErrNameNotAllowed) {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeNameNotAllowed, err.Error())
		return false
	} else if err != nil {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidNickname, err.Error())
		return false
	}
	taken, err := s.store.NameTaken(r.Context(), name)
	if err != nil {
		s.internalError(w, r, err)
		return false
	}
	if taken {
		writeError(w, http.StatusConflict, apigen.ErrorCodeNameTaken, "an account already has this name")
		return false
	}
	return true
}

func (s *server) renameAccount(w http.ResponseWriter, r *http.Request, p store.Player, name string) (store.Player, bool) {
	if !validUsername(w, name) {
		return p, false
	}
	now := s.cfg.Now()
	if p.NameChangedAt != nil {
		if next := p.NameChangedAt.Add(nameChangeGap); now.Before(next) {
			writeError(w, http.StatusConflict, apigen.ErrorCodeNameChangeTooSoon, "the name can change again from "+next.UTC().Format(time.RFC3339))
			return p, false
		}
	}
	renamed, err := s.store.RenameAccount(r.Context(), p.ID, name, now)
	switch {
	case errors.Is(err, store.ErrNameTaken):
		writeError(w, http.StatusConflict, apigen.ErrorCodeNameTaken, "an account already has this name")
		return p, false
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnauthorized, apigen.ErrorCodeNoSession, "the account ended during the rename")
		return p, false
	case err != nil:
		s.internalError(w, r, err)
		return p, false
	}
	return renamed, true
}

func (s *server) DeleteMe(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	isAccount := p.Kind == store.KindUser
	if isAccount {
		if _, ok := s.requireRecentSignIn(w, r, p); !ok {
			return
		}
	}
	s.games.SignOut(p.ID)
	if err := s.store.DeletePlayer(r.Context(), p.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
		s.internalError(w, r, err)
		return
	}
	if isAccount {
		ctx, cancel := outlivingRequest(r)
		defer cancel()
		if err := s.cfg.Accounts.DeleteUser(ctx, *p.FirebaseUID); err != nil {
			s.log.ErrorContext(r.Context(), "deleted the account, but not its Firebase user", "error", err, "firebase_uid", *p.FirebaseUID, "request_id", requestIDFrom(r.Context()))
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func toAPIPlayer(p store.Player) apigen.Player {
	return apigen.Player{
		ID:                     p.ID,
		Nickname:               p.Nickname,
		Kind:                   apigen.PlayerKind(p.Kind),
		GhostConsent:           p.GhostConsent,
		CreatedAt:              p.CreatedAt,
		NameChangedAt:          p.NameChangedAt,
		HiddenFromLeaderboards: p.HiddenFromLeaderboards,
	}
}
