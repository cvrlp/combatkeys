package api

import (
	"encoding/json"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code apigen.ErrorCode, message string) {
	writeJSON(w, status, apigen.Error{Code: code, Message: message})
}

func (s *server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.ErrorContext(r.Context(), "internal error", "error", err, "request_id", requestIDFrom(r.Context()))
	writeError(w, http.StatusInternalServerError, apigen.ErrorCodeInternal, "internal error")
}
