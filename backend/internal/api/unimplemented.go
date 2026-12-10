package api

import (
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func notImplemented(w http.ResponseWriter) {
	writeError(w, http.StatusNotImplemented, apigen.ErrorCodeNotImplemented, "this endpoint is not built yet")
}

func (s *server) SubmitResult(w http.ResponseWriter, _ *http.Request, _ apigen.SubmitResultParams) {
	notImplemented(w)
}

func (s *server) ListMyResults(w http.ResponseWriter, _ *http.Request, _ apigen.ListMyResultsParams) {
	notImplemented(w)
}
