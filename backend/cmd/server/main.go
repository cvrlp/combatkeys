package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/api"
	"github.com/cvrlp/combatkeys/backend/internal/captcha"
	"github.com/cvrlp/combatkeys/backend/internal/frontdoor"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/mail"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/retention"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/visitor"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)
	err := run(ctx, os.Getenv, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "server:", err)
		os.Exit(1)
	}
}

const (
	drainTimeout     = 3 * time.Minute
	dbWait           = 30 * time.Second
	dbRetryDelay     = 500 * time.Millisecond
	listenRetryDelay = time.Second
	retentionEvery   = 24 * time.Hour
)

func run(ctx context.Context, getenv func(string) string, stdout io.Writer) error {
	cfg, err := loadConfig(getenv)
	if err != nil {
		return err
	}
	logger, flushReports, err := newLogger(stdout, cfg.logLevel, sentry.ClientOptions{
		Dsn:     cfg.sentryDSN,
		Release: cfg.release,
	})
	if err != nil {
		return err
	}
	defer flushReports()

	pool, err := pgxpool.New(ctx, cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	if err := waitForDatabase(ctx, pool, logger); err != nil {
		return err
	}

	accounts, err := account.NewFirebase(ctx, cfg.firebase)
	if err != nil {
		return err
	}
	if cfg.firebase.EmulatorHost != "" {
		logger.Warn("using the Firebase Auth Emulator, which accepts unsigned sign-in tokens", "host", cfg.firebase.EmulatorHost)
	}

	st := store.New(pool)
	games := game.NewService(st, results.New(st), game.DefaultConfig(), logger)
	visitors := visitor.New(cfg.clientIPHeader, []byte(cfg.visitorKey))
	apiConfig := api.Config{
		WebOrigin:    cfg.webOrigin,
		CookieDomain: cfg.cookieDomain,
		Accounts:     accounts,
		Captcha:      captcha.NewTurnstile(cfg.turnstileSecret),
	}
	if cfg.clientIPHeader != "" {
		apiConfig.Visitor = visitors.Address
	}
	if cfg.mail == (mail.Settings{}) {
		logger.Warn("SMTP_PASSWORD is not set, so Firebase sends its own plain account emails")
	} else {
		apiConfig.Mailer = mail.NewSender(cfg.mail)
	}
	handler := api.NewHandler(st, games, apiConfig, logger)
	if cfg.siteURL != nil {
		handler = frontdoor.New(handler, frontdoor.Config{
			Site:         cfg.siteURL,
			FirebaseAuth: cfg.firebaseAuthOrigin,
			Visitor:      visitors.Sign,
		}, logger)
		logger.Info("serving the site too", "site", cfg.siteURL.String())
	}
	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	backgroundCtx, stopBackground := context.WithCancel(context.WithoutCancel(ctx))
	var background sync.WaitGroup
	background.Go(func() { followSignOuts(backgroundCtx, st, games, logger) })
	background.Go(func() { retention.Run(backgroundCtx, st, retentionEvery, logger) })
	defer background.Wait()
	defer stopBackground()

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	logger.Info("listening", "addr", cfg.addr)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	drainCtx, stopDraining := context.WithTimeout(context.WithoutCancel(ctx), drainTimeout)
	defer stopDraining()
	if err := games.Drain(drainCtx); err != nil {
		logger.Warn("races were cut short", "err", err)
	}
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	logger.Info("stopped")
	return nil
}

func waitForDatabase(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, dbWait)
	defer cancel()
	for {
		err := pool.Ping(ctx)
		if err == nil {
			return nil
		}
		logger.Warn("the database doesn't answer yet", "err", err)
		select {
		case <-time.After(dbRetryDelay):
		case <-ctx.Done():
			return fmt.Errorf("reach the database: %w", err)
		}
	}
}

func followSignOuts(ctx context.Context, st *store.Store, games *game.Service, logger *slog.Logger) {
	for {
		err := st.ListenSignOuts(ctx, games.SignOut)
		if err == nil {
			return
		}
		logger.Error("stopped hearing about bans; trying again", "err", err)
		select {
		case <-time.After(listenRetryDelay):
		case <-ctx.Done():
			return
		}
	}
}
