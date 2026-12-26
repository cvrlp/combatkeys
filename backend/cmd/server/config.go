package main

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"net/url"

	"github.com/getsentry/sentry-go"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/mail"
)

const minVisitorKey = 32

type config struct {
	databaseURL        string
	addr               string
	webOrigin          string
	cookieDomain       string
	siteURL            *url.URL
	firebaseAuthOrigin *url.URL
	clientIPHeader     string
	visitorKey         string
	logLevel           slog.Level
	firebase           account.Settings
	turnstileSecret    string
	mail               mail.Settings
	sentryDSN          string
	release            string
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		databaseURL:     getenv("DATABASE_URL"),
		addr:            cmp.Or(getenv("ADDR"), ":8080"),
		webOrigin:       cmp.Or(getenv("WEB_ORIGIN"), "http://localhost:3000"),
		cookieDomain:    getenv("COOKIE_DOMAIN"),
		clientIPHeader:  getenv("CLIENT_IP_HEADER"),
		visitorKey:      getenv("VISITOR_KEY"),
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
	if cfg.mail, err = mail.LoadSettings(getenv); err != nil {
		return config{}, err
	}
	if site := getenv("SITE_URL"); site != "" {
		if cfg.siteURL, err = parseOrigin("SITE_URL", site); err != nil {
			return config{}, err
		}
		if cfg.firebaseAuthOrigin, err = parseOrigin("FIREBASE_AUTH_ORIGIN", getenv("FIREBASE_AUTH_ORIGIN")); err != nil {
			return config{}, err
		}
	}
	if cfg.clientIPHeader != "" && len(cfg.visitorKey) < minVisitorKey {
		return config{}, fmt.Errorf("VISITOR_KEY must have at least %d characters when CLIENT_IP_HEADER is set", minVisitorKey)
	}
	if cfg.sentryDSN != "" {
		if _, err := sentry.NewDsn(cfg.sentryDSN); err != nil {
			return config{}, fmt.Errorf("SENTRY_DSN: %w", err)
		}
	}
	return cfg, nil
}

func parseOrigin(name, value string) (*url.URL, error) {
	u, err := url.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%s must be an address like https://example.com, not %q", name, value)
	}
	return u, nil
}
