package api

import (
	"log/slog"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

type Config struct {
	WebOrigin string
}

type server struct {
	store *store.Store
	log   *slog.Logger
}

var _ apigen.ServerInterface = (*server)(nil)

func NewHandler(st *store.Store, cfg Config, log *slog.Logger) http.Handler {
	s := &server{store: st, log: log}
	routes := apigen.HandlerWithOptions(s, apigen.StdHTTPServerOptions{
		ErrorHandlerFunc: invalidParams,
	})
	return withMiddleware(routes, cfg, log)
}

func invalidParams(w http.ResponseWriter, _ *http.Request, err error) {
	writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, err.Error())
}
