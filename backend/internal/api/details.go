package api

import (
	"errors"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func (s *server) SetDetails(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	if p.Kind != store.KindUser {
		writeError(w, http.StatusForbidden, apigen.ErrorCodeNotAnAccount, "only an account can do this")
		return
	}
	var body apigen.Details
	if !decodeJSON(w, r, &body) {
		return
	}
	d, err := player.CleanDetails(player.Details{Bio: body.Bio, GitHub: body.Github, X: body.X, Website: body.Website})
	if detailsErr, ok := errors.AsType[*player.DetailsError](err); ok {
		code, message := detailsErrorCode(detailsErr)
		writeError(w, http.StatusBadRequest, code, message)
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	err = s.store.SetDetails(r.Context(), p.ID, store.Details{Bio: &d.Bio, GitHub: &d.GitHub, X: &d.X, Website: &d.Website})
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, apigen.ErrorCodeNoSession, "the account ended during the save")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, apigen.Details{Bio: d.Bio, Github: d.GitHub, X: d.X, Website: d.Website})
}

func detailsErrorCode(e *player.DetailsError) (apigen.ErrorCode, string) {
	switch {
	case e.Field == "bio" && e.Blocked:
		return apigen.ErrorCodeBioNotAllowed, "the bio has a word that isn't allowed"
	case e.Field == "bio":
		return apigen.ErrorCodeInvalidBio, "the bio must be up to 250 printable ASCII characters on up to 5 lines"
	case e.Field == "github" && e.Blocked:
		return apigen.ErrorCodeLinkNotAllowed, "that GitHub username isn't allowed"
	case e.Field == "github":
		return apigen.ErrorCodeInvalidGithub, "that isn't a GitHub username"
	case e.Field == "x" && e.Blocked:
		return apigen.ErrorCodeLinkNotAllowed, "that X username isn't allowed"
	case e.Field == "x":
		return apigen.ErrorCodeInvalidX, "that isn't an X username"
	case e.Blocked:
		return apigen.ErrorCodeLinkNotAllowed, "that website isn't allowed"
	default:
		return apigen.ErrorCodeInvalidWebsite, "the website must be an https link of up to 200 characters"
	}
}
