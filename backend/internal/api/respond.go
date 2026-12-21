package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

const statusClientClosedRequest = 499

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code apigen.ErrorCode, message string) {
	writeJSON(w, status, apigen.Error{Code: code, Message: message})
}

func (s *server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(r.Context().Err(), context.Canceled) {
		s.log.InfoContext(r.Context(), "the visitor left during a request", "error", err, "request_id", requestIDFrom(r.Context()))
		w.WriteHeader(statusClientClosedRequest)
		return
	}
	s.log.ErrorContext(r.Context(), "internal error", "error", err, "request_id", requestIDFrom(r.Context()))
	writeError(w, http.StatusInternalServerError, apigen.ErrorCodeInternal, "internal error")
}
