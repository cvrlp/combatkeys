package engine

import "math"

const secondMs = 1000

func Consistency(events []Keystroke, durationMs int64) float64 {
	seconds := durationMs / secondMs
	if seconds < 2 {
		return 100
	}

	counts := make([]float64, seconds)
	typed := 0.0
	for _, e := range events {
		if second := e.T / secondMs; e.Key != Backspace && second < seconds {
			counts[second]++
			typed++
		}
	}
	if typed == 0 {
		return 0
	}

	average := typed / float64(seconds)
	variance := 0.0
	for _, count := range counts {
		variance += (count - average) * (count - average)
	}
	variance /= float64(seconds)
	return 100 * max(0, 1-math.Sqrt(variance)/average)
}
