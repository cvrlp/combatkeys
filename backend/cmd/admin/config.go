package main

import (
	"errors"

	"github.com/cvrlp/combatkeys/backend/internal/account"
)

type config struct {
	databaseURL string
	firebase    account.Settings
}

func loadConfig(getenv func(string) string, usesFirebase bool) (config, error) {
	cfg := config{databaseURL: getenv("DATABASE_URL")}
	if cfg.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is not set")
	}
	if usesFirebase {
		var err error
		if cfg.firebase, err = account.LoadSettings(getenv); err != nil {
			return config{}, err
		}
	}
	return cfg, nil
}
