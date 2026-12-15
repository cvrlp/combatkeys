package api

import (
	"context"
	"net/http"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func (s *server) GetHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, apigen.Status{Status: "ok"})
}

func (s *server) GetReadyz(w http.ResponseWriter, r *http.Request) {
	if s.games.Draining() {
		writeError(w, http.StatusServiceUnavailable, apigen.ErrorCodeNotReady, "the server is restarting")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		s.log.WarnContext(ctx, "not ready", "error", err, "request_id", requestIDFrom(ctx))
		writeError(w, http.StatusServiceUnavailable, apigen.ErrorCodeNotReady, "the database is not reachable")
		return
	}
	writeJSON(w, http.StatusOK, apigen.Status{Status: "ok"})
}
