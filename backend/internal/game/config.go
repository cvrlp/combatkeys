package game

import "time"

type Config struct {
	Countdown   time.Duration
	IdleTimeout time.Duration
	MaxPlayers  int
}

func DefaultConfig() Config {
	return Config{
		Countdown:   5 * time.Second,
		IdleTimeout: 5 * time.Minute,
		MaxPlayers:  8,
	}
}
