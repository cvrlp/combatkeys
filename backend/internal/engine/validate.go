package engine

import (
	"errors"
	"fmt"
)

const (
	MaxEvents       = 5000
	MaxDurationMs   = 600_000
	MaxPlausibleWPM = 350
)

var (
	ErrInvalidEvents = errors.New("invalid events")
	ErrImplausible   = errors.New("implausible result")
)

func ValidateEvents(events []Keystroke) error {
	if len(events) == 0 {
		return fmt.Errorf("%w: no events", ErrInvalidEvents)
	}
	if events[0].T != 0 {
		return fmt.Errorf("%w: event 0 has t=%d, want 0", ErrInvalidEvents, events[0].T)
	}
	for i, e := range events {
		if err := ValidateNext(events[:i], e); err != nil {
			return err
		}
	}
	return nil
}

func ValidateNext(recorded []Keystroke, k Keystroke) error {
	i := len(recorded)
	if i >= MaxEvents {
		return fmt.Errorf("%w: event %d is past the limit of %d events", ErrInvalidEvents, i, MaxEvents)
	}
	if !validKey(k.Key) {
		return fmt.Errorf("%w: event %d has key %q, want one printable ASCII character or %s", ErrInvalidEvents, i, k.Key, Backspace)
	}
	if k.T < 0 {
		return fmt.Errorf("%w: event %d has t=%d, before the start", ErrInvalidEvents, i, k.T)
	}
	if i > 0 && k.T < recorded[i-1].T {
		return fmt.Errorf("%w: event %d has t=%d, before the previous t=%d", ErrInvalidEvents, i, k.T, recorded[i-1].T)
	}
	if k.T > MaxDurationMs {
		return fmt.Errorf("%w: event %d has t=%d, past the %d ms limit", ErrInvalidEvents, i, k.T, MaxDurationMs)
	}
	return nil
}

func validKey(key string) bool {
	return key == Backspace || (len(key) == 1 && printable(key[0]))
}

func Replay(text string, events []Keystroke) (State, error) {
	if err := ValidateEvents(events); err != nil {
		return State{}, err
	}
	s := NewState(text)
	for i, e := range events {
		if s.Finished {
			return State{}, fmt.Errorf("%w: event %d comes after the text was finished", ErrInvalidEvents, i)
		}
		s = Apply(s, e)
	}
	return s, nil
}

func CheckPlausible(s Stats) error {
	if s.DurationMs <= 0 {
		return fmt.Errorf("%w: it took %d ms", ErrImplausible, s.DurationMs)
	}
	if s.WPM > MaxPlausibleWPM {
		return fmt.Errorf("%w: %.1f WPM is over the %d WPM limit", ErrImplausible, s.WPM, MaxPlausibleWPM)
	}
	return nil
}
