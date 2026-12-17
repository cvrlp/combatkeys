package main

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

type config struct {
	databaseURL            string
	addr                   string
	webOrigin              string
	cookieDomain           string
	logLevel               slog.Level
	firebaseProjectID      string
	firebaseServiceAccount string
	authEmulatorHost       string
	turnstileSecret        string
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		databaseURL:            getenv("DATABASE_URL"),
		addr:                   cmp.Or(getenv("ADDR"), ":8080"),
		webOrigin:              cmp.Or(getenv("WEB_ORIGIN"), "http://localhost:3000"),
		cookieDomain:           getenv("COOKIE_DOMAIN"),
		firebaseProjectID:      getenv("FIREBASE_PROJECT_ID"),
		firebaseServiceAccount: getenv("FIREBASE_SERVICE_ACCOUNT"),
		authEmulatorHost:       getenv("FIREBASE_AUTH_EMULATOR_HOST"),
		turnstileSecret:        getenv("TURNSTILE_SECRET"),
	}
	if cfg.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is not set")
	}
	if err := cfg.logLevel.UnmarshalText([]byte(cmp.Or(getenv("LOG_LEVEL"), "info"))); err != nil {
		return config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	if err := cfg.checkAccounts(); err != nil {
		return config{}, err
	}
	return cfg, nil
}

func (cfg config) checkAccounts() error {
	switch {
	case cfg.firebaseProjectID == "":
		return errors.New("FIREBASE_PROJECT_ID is not set")
	case cfg.turnstileSecret == "":
		return errors.New("TURNSTILE_SECRET is not set")
	case cfg.authEmulatorHost == "" && cfg.firebaseServiceAccount == "":
		return errors.New("FIREBASE_SERVICE_ACCOUNT is not set, and it's needed unless FIREBASE_AUTH_EMULATOR_HOST is")
	case cfg.authEmulatorHost != "" && cfg.firebaseServiceAccount != "":
		return errors.New("FIREBASE_AUTH_EMULATOR_HOST and FIREBASE_SERVICE_ACCOUNT can't both be set")
	case cfg.authEmulatorHost != "" && !strings.HasPrefix(cfg.firebaseProjectID, "demo-"):
		return errors.New("FIREBASE_AUTH_EMULATOR_HOST is set, so FIREBASE_PROJECT_ID must start with demo-")
	}
	return nil
}
