package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

type Config struct {
	WebOrigin    string
	CookieDomain string
	Now          func() time.Time
}

type server struct {
	store *store.Store
	games *game.Service
	cfg   Config
	log   *slog.Logger
}

var _ apigen.ServerInterface = (*server)(nil)

func NewHandler(st *store.Store, games *game.Service, cfg Config, log *slog.Logger) http.Handler {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	s := &server{store: st, games: games, cfg: cfg, log: log}
	routes := apigen.HandlerWithOptions(s, apigen.StdHTTPServerOptions{
		ErrorHandlerFunc: invalidParams,
	})
	return withMiddleware(routes, cfg, log)
}

func invalidParams(w http.ResponseWriter, _ *http.Request, err error) {
	writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, err.Error())
}
