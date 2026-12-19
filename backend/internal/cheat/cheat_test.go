package cheat_test

import (
	"slices"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/cheat"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

var person = []int64{45, 80, 60, 120, 55, 95, 70}

func cycle(gaps []int64, count int) []int64 {
	out := make([]int64, count)
	for i := range out {
		out[i] = gaps[i%len(gaps)]
	}
	return out
}

func typed(gaps []int64) []engine.Keystroke {
	events := []engine.Keystroke{{Key: "a", T: 0}}
	for _, gap := range gaps {
		events = append(events, engine.Keystroke{Key: "a", T: events[len(events)-1].T + gap})
	}
	return events
}

func check(t *testing.T, gaps []int64, want cheat.Verdict) {
	t.Helper()
	if got := cheat.Check(typed(gaps)); got != want {
		t.Errorf("Check() = %q, want %q", got, want)
	}
}

func TestFixedDelayIsTooEven(t *testing.T) {
	check(t, cycle([]int64{100}, 59), cheat.TooEven)
}

func TestSmallJitterIsTooEven(t *testing.T) {
	check(t, cycle([]int64{90, 100, 110}, 59), cheat.TooEven)
}

func TestPersonPasses(t *testing.T) {
	check(t, cycle(person, 59), cheat.Passed)
}

func TestSteadyFastPersonPasses(t *testing.T) {
	check(t, cycle([]int64{40, 55, 35, 70, 45, 60, 50, 85}, 199), cheat.Passed)
}

func TestEvennessNeedsFortyGaps(t *testing.T) {
	check(t, cycle([]int64{100}, 39), cheat.Passed)
	check(t, cycle([]int64{100}, 40), cheat.TooEven)
}

func TestPausesDontHideEvenTyping(t *testing.T) {
	gaps := cycle([]int64{100}, 50)
	for _, at := range []int{10, 20, 30} {
		gaps = slices.Insert(gaps, at, 5000)
	}
	check(t, gaps, cheat.TooEven)
}

func TestPausesDontCountTowardsFortyGaps(t *testing.T) {
	check(t, append(cycle([]int64{1000}, 39), 1001), cheat.Passed)
}

func TestSlowEvenTypingIsTooEven(t *testing.T) {
	check(t, cycle([]int64{1000}, 40), cheat.TooEven)
}

func TestBurstIsTooFast(t *testing.T) {
	check(t, slices.Concat(cycle(person, 59), cycle([]int64{10}, 9), cycle(person, 20)), cheat.TooFast)
}

func TestBurstLimit(t *testing.T) {
	before := cycle(person, 59)
	check(t, slices.Concat(before, cycle([]int64{17}, 8), []int64{14}), cheat.Passed)
	check(t, slices.Concat(before, cycle([]int64{17}, 8), []int64{13}), cheat.TooFast)
}

func TestShortBurstPasses(t *testing.T) {
	check(t, slices.Concat(cycle(person, 30), cycle([]int64{5}, 4), cycle(person, 30)), cheat.Passed)
}

func TestTooFastWinsOverTooEven(t *testing.T) {
	check(t, cycle([]int64{5}, 59), cheat.TooFast)
}

func TestBackspaceCountsTowardsEvenness(t *testing.T) {
	events := typed(cycle([]int64{100}, 59))
	for i := 1; i < len(events); i += 2 {
		events[i].Key = engine.Backspace
	}
	if got := cheat.Check(events); got != cheat.TooEven {
		t.Errorf("Check() = %q, want %q", got, cheat.TooEven)
	}
}

func TestHeldBackspacePasses(t *testing.T) {
	events := typed(slices.Concat(cycle(person, 30), cycle([]int64{15}, 12), cycle(person, 30)))
	for i := 31; i < 43; i++ {
		events[i].Key = engine.Backspace
	}
	if got := cheat.Check(events); got != cheat.Passed {
		t.Errorf("Check() = %q, want %q", got, cheat.Passed)
	}
}

func TestBackspaceDoesntHideABurst(t *testing.T) {
	events := typed(slices.Concat(cycle(person, 30), cycle([]int64{7}, 20), cycle(person, 30)))
	for i := 31; i < 51; i += 2 {
		events[i].Key = engine.Backspace
	}
	if got := cheat.Check(events); got != cheat.TooFast {
		t.Errorf("Check() = %q, want %q", got, cheat.TooFast)
	}
}

func TestAllKeysAtOnceIsTooFast(t *testing.T) {
	check(t, cycle([]int64{0}, 9), cheat.TooFast)
}

func TestNoTypingPasses(t *testing.T) {
	if got := cheat.Check(nil); got != cheat.Passed {
		t.Errorf("Check(nil) = %q, want %q", got, cheat.Passed)
	}
}
