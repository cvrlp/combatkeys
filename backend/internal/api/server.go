package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/mail"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

type Accounts interface {
	Verify(ctx context.Context, idToken string) (account.Identity, error)
	RevokeSessions(ctx context.Context, uid string) error
	DeleteUser(ctx context.Context, uid string) error
	VerificationCode(ctx context.Context, email string) (string, error)
	PasswordResetCode(ctx context.Context, email string) (string, error)
	EmailChangeCode(ctx context.Context, email, newEmail string) (string, error)
}

type Captcha interface {
	Check(ctx context.Context, token string) error
}

type Mailer interface {
	Send(ctx context.Context, m mail.Message) error
}

type Config struct {
	WebOrigin    string
	CookieDomain string
	Now          func() time.Time
	Accounts     Accounts
	Captcha      Captcha
	Mailer       Mailer
	NewNickname  func() string
	Visitor      func(*http.Request) string
}

type server struct {
	store   *store.Store
	results *results.Service
	games   *game.Service
	cfg     Config
	emails  *emailLimits
	log     *slog.Logger
}

var _ apigen.ServerInterface = (*server)(nil)

func NewHandler(st *store.Store, games *game.Service, cfg Config, log *slog.Logger) http.Handler {
	if cfg.NewNickname == nil {
		cfg.NewNickname = player.RandomNickname
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	s := &server{store: st, results: results.New(st), games: games, cfg: cfg, emails: newEmailLimits(), log: log}
	routes := apigen.HandlerWithOptions(s, apigen.StdHTTPServerOptions{
		ErrorHandlerFunc: invalidParams,
	})
	return withMiddleware(routes, cfg, log)
}

func invalidParams(w http.ResponseWriter, _ *http.Request, err error) {
	writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, err.Error())
}
