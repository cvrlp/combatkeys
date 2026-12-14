package game

import "time"

type Config struct {
	Countdown        time.Duration
	ProgressInterval time.Duration
	MaxRaceDuration  time.Duration
	ClockTolerance   time.Duration
	StallTolerance   time.Duration
	MaxRTT           time.Duration
	IdleTimeout      time.Duration
	TypingTimeout    time.Duration
	RejoinTime       time.Duration
	QuickRaceWait    time.Duration
	MaxPlayers       int
	RaceSize         int
	GhostReaction    time.Duration
	DefaultWPM       float64
	MaxRooms         int

	HelloTimeout            time.Duration
	KeepaliveInterval       time.Duration
	WriteTimeout            time.Duration
	SendBuffer              int
	MaxMessageBytes         int64
	MaxBatchEvents          int
	MessagesPerSecond       int
	MaxConnectionsPerPlayer int
}

func DefaultConfig() Config {
	return Config{
		Countdown:        5 * time.Second,
		ProgressInterval: 100 * time.Millisecond,
		MaxRaceDuration:  10 * time.Minute,
		ClockTolerance:   300 * time.Millisecond,
		StallTolerance:   2 * time.Second,
		MaxRTT:           time.Second,
		IdleTimeout:      5 * time.Minute,
		TypingTimeout:    30 * time.Second,
		RejoinTime:       15 * time.Second,
		QuickRaceWait:    5 * time.Second,
		MaxPlayers:       8,
		RaceSize:         4,
		GhostReaction:    600 * time.Millisecond,
		DefaultWPM:       50,
		MaxRooms:         1000,

		HelloTimeout:            10 * time.Second,
		KeepaliveInterval:       15 * time.Second,
		WriteTimeout:            5 * time.Second,
		SendBuffer:              64,
		MaxMessageBytes:         4096,
		MaxBatchEvents:          200,
		MessagesPerSecond:       30,
		MaxConnectionsPerPlayer: 4,
	}
}
