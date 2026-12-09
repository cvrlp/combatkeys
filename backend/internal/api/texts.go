package api

import (
	"errors"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func (s *server) GetRandomText(w http.ResponseWriter, r *http.Request, params apigen.GetRandomTextParams) {
	var exclude string
	if params.Exclude != nil {
		exclude = *params.Exclude
	}
	text, err := s.store.RandomText(r.Context(), exclude)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusServiceUnavailable, apigen.ErrorCodeNoTexts, "no texts are loaded")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, apigen.Text{
		ID:      text.ID,
		Body:    text.Body,
		Source:  text.Source,
		License: apigen.TextLicense(text.License),
	})
}
