package main

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"

	"github.com/getsentry/sentry-go"

	"github.com/cvrlp/combatkeys/backend/internal/account"
)

type config struct {
	databaseURL     string
	addr            string
	webOrigin       string
	cookieDomain    string
	logLevel        slog.Level
	firebase        account.Settings
	turnstileSecret string
	sentryDSN       string
	release         string
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		databaseURL:     getenv("DATABASE_URL"),
		addr:            cmp.Or(getenv("ADDR"), ":8080"),
		webOrigin:       cmp.Or(getenv("WEB_ORIGIN"), "http://localhost:3000"),
		cookieDomain:    getenv("COOKIE_DOMAIN"),
		turnstileSecret: getenv("TURNSTILE_SECRET"),
		sentryDSN:       getenv("SENTRY_DSN"),
		release:         getenv("FLY_IMAGE_REF"),
	}
	if cfg.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is not set")
	}
	if err := cfg.logLevel.UnmarshalText([]byte(cmp.Or(getenv("LOG_LEVEL"), "info"))); err != nil {
		return config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	var err error
	if cfg.firebase, err = account.LoadSettings(getenv); err != nil {
		return config{}, err
	}
	if cfg.turnstileSecret == "" {
		return config{}, errors.New("TURNSTILE_SECRET is not set")
	}
	if cfg.sentryDSN != "" {
		if _, err := sentry.NewDsn(cfg.sentryDSN); err != nil {
			return config{}, fmt.Errorf("SENTRY_DSN: %w", err)
		}
	}
	return cfg, nil
}
