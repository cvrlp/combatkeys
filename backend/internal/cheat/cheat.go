package cheat

import (
	"math"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

const (
	BurstKeys    = 10
	MinBurstMs   = 150
	MinGaps      = 40
	PauseMs      = 1000
	MinVariation = 0.2
)

type Verdict string

const (
	Passed  Verdict = "passed"
	TooFast Verdict = "too_fast"
	TooEven Verdict = "too_even"
)

func Check(events []engine.Keystroke) Verdict {
	if tooFast(events) {
		return TooFast
	}
	if tooEven(events) {
		return TooEven
	}
	return Passed
}

func tooFast(events []engine.Keystroke) bool {
	var typed []int64
	for _, e := range events {
		if e.Key == engine.Backspace {
			continue
		}
		typed = append(typed, e.T)
		if first := len(typed) - BurstKeys; first >= 0 && e.T-typed[first] < MinBurstMs {
			return true
		}
	}
	return false
}

func tooEven(events []engine.Keystroke) bool {
	var gaps []float64
	sum := 0.0
	for i := 1; i < len(events); i++ {
		if gap := events[i].T - events[i-1].T; gap <= PauseMs {
			gaps = append(gaps, float64(gap))
			sum += float64(gap)
		}
	}
	if len(gaps) < MinGaps {
		return false
	}

	average := sum / float64(len(gaps))
	variance := 0.0
	for _, gap := range gaps {
		variance += (gap - average) * (gap - average)
	}
	variance /= float64(len(gaps))
	return math.Sqrt(variance) < MinVariation*average
}
