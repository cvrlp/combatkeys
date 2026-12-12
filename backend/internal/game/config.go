package game

import "time"

type Config struct {
	Countdown        time.Duration
	ProgressInterval time.Duration
	MaxRaceDuration  time.Duration
	ClockTolerance   time.Duration
	StallTolerance   time.Duration
	IdleTimeout      time.Duration
	MaxPlayers       int
}

func DefaultConfig() Config {
	return Config{
		Countdown:        5 * time.Second,
		ProgressInterval: 100 * time.Millisecond,
		MaxRaceDuration:  10 * time.Minute,
		ClockTolerance:   300 * time.Millisecond,
		StallTolerance:   2 * time.Second,
		IdleTimeout:      5 * time.Minute,
		MaxPlayers:       8,
	}
}
