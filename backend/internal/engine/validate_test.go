package engine_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

func key(k string, t int64) engine.Keystroke {
	return engine.Keystroke{Key: k, T: t}
}

func TestValidateEventsAccepts(t *testing.T) {
	cases := map[string][]engine.Keystroke{
		"ties and a backspace":    {key("a", 0), key("b", 0), key(engine.Backspace, 5)},
		"lowest and highest keys": {key(" ", 0), key("~", 1)},
		"exactly the longest run": {key("a", 0), key("b", engine.MaxDurationMs)},
		"exactly the most events": slices.Repeat([]engine.Keystroke{key("a", 0)}, engine.MaxEvents),
	}
	for name, events := range cases {
		if err := engine.ValidateEvents(events); err != nil {
			t.Errorf("%s: ValidateEvents = %v, want nil", name, err)
		}
	}
}

func TestValidateEventsRejects(t *testing.T) {
	cases := map[string][]engine.Keystroke{
		"no events":         nil,
		"first t isn't 0":   {key("a", 5)},
		"t goes backwards":  {key("a", 0), key("b", 10), key("c", 9)},
		"past the longest":  {key("a", 0), key("b", engine.MaxDurationMs+1)},
		"too many events":   slices.Repeat([]engine.Keystroke{key("a", 0)}, engine.MaxEvents+1),
		"two characters":    {key("ab", 0)},
		"non-ASCII":         {key("é", 0)},
		"newline":           {key("\n", 0)},
		"delete character":  {key("\x7f", 0)},
		"named key":         {key("Enter", 0)},
		"empty key":         {key("", 0)},
		"bad key not first": {key("a", 0), key("b", 1), key("Shift", 2)},
	}
	for name, events := range cases {
		if err := engine.ValidateEvents(events); !errors.Is(err, engine.ErrInvalidEvents) {
			t.Errorf("%s: ValidateEvents = %v, want ErrInvalidEvents", name, err)
		}
	}
}

func TestValidateEventsNamesTheBadEvent(t *testing.T) {
	err := engine.ValidateEvents([]engine.Keystroke{key("a", 0), key("b", 10), key("c", 9)})
	if err == nil || !strings.Contains(err.Error(), "event 2") {
		t.Errorf("ValidateEvents = %v, want it to name event 2", err)
	}
}

type nextCase struct {
	recorded []engine.Keystroke
	next     engine.Keystroke
}

func TestValidateNextAccepts(t *testing.T) {
	cases := map[string]nextCase{
		"the first key at the start":    {nil, key("a", 0)},
		"the first key after the start": {nil, key("a", 250)},
		"a tie":                         {[]engine.Keystroke{key("a", 100)}, key("b", 100)},
		"a backspace":                   {[]engine.Keystroke{key("a", 100)}, key(engine.Backspace, 150)},
		"exactly the longest run":       {nil, key("a", engine.MaxDurationMs)},
		"exactly the most events":       {slices.Repeat([]engine.Keystroke{key("a", 0)}, engine.MaxEvents-1), key("a", 0)},
	}
	for name, c := range cases {
		if err := engine.ValidateNext(c.recorded, c.next); err != nil {
			t.Errorf("%s: ValidateNext = %v, want nil", name, err)
		}
	}
}

func TestValidateNextRejects(t *testing.T) {
	cases := map[string]nextCase{
		"t goes backwards": {[]engine.Keystroke{key("a", 100)}, key("b", 99)},
		"t before 0":       {nil, key("a", -1)},
		"past the longest": {nil, key("a", engine.MaxDurationMs+1)},
		"too many events":  {slices.Repeat([]engine.Keystroke{key("a", 0)}, engine.MaxEvents), key("a", 0)},
		"two characters":   {nil, key("ab", 5)},
		"non-ASCII":        {nil, key("é", 5)},
		"empty key":        {nil, key("", 5)},
	}
	for name, c := range cases {
		if err := engine.ValidateNext(c.recorded, c.next); !errors.Is(err, engine.ErrInvalidEvents) {
			t.Errorf("%s: ValidateNext = %v, want ErrInvalidEvents", name, err)
		}
	}
}

func TestReplay(t *testing.T) {
	s, err := engine.Replay("ab", []engine.Keystroke{key("a", 0), key("x", 40), key(engine.Backspace, 60), key("b", 100)})
	if err != nil || !s.Finished || s.DurationMs != 100 || s.TotalKeystrokes != 3 || s.CorrectKeystrokes != 2 {
		t.Errorf("finished on the last event: %+v, %v; want finished at 100 ms with 2 of 3 keystrokes correct", s, err)
	}

	s, err = engine.Replay("ab", []engine.Keystroke{key("a", 0)})
	if err != nil || s.Finished || s.CorrectLength != 1 {
		t.Errorf("unfinished: %+v, %v; want 1 correct character, not finished, no error", s, err)
	}

	if _, err := engine.Replay("ab", []engine.Keystroke{key("a", 0), key("b", 100), key("c", 150)}); !errors.Is(err, engine.ErrInvalidEvents) {
		t.Errorf("an event after the finish: err = %v, want ErrInvalidEvents", err)
	}
	if _, err := engine.Replay("ab", []engine.Keystroke{key("a", 5), key("b", 100)}); !errors.Is(err, engine.ErrInvalidEvents) {
		t.Errorf("invalid events: err = %v, want ErrInvalidEvents", err)
	}
}

func TestCheckPlausible(t *testing.T) {
	if err := engine.CheckPlausible(engine.Stats{DurationMs: 1000, WPM: engine.MaxPlausibleWPM}); err != nil {
		t.Errorf("exactly the fastest: %v, want nil", err)
	}
	for name, stats := range map[string]engine.Stats{
		"no time passed": {DurationMs: 0},
		"too fast":       {DurationMs: 1000, WPM: engine.MaxPlausibleWPM + 0.01},
	} {
		if err := engine.CheckPlausible(stats); !errors.Is(err, engine.ErrImplausible) {
			t.Errorf("%s: %v, want ErrImplausible", name, err)
		}
	}
}
