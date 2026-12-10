package main

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
)

type config struct {
	databaseURL  string
	addr         string
	webOrigin    string
	cookieDomain string
	logLevel     slog.Level
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		databaseURL:  getenv("DATABASE_URL"),
		addr:         cmp.Or(getenv("ADDR"), ":8080"),
		webOrigin:    cmp.Or(getenv("WEB_ORIGIN"), "http://localhost:3000"),
		cookieDomain: getenv("COOKIE_DOMAIN"),
	}
	if cfg.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is not set")
	}
	if err := cfg.logLevel.UnmarshalText([]byte(cmp.Or(getenv("LOG_LEVEL"), "info"))); err != nil {
		return config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	return cfg, nil
}
