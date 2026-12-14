package engine_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

func wordKeys(keys string, everyMs int64) []engine.Keystroke {
	events := make([]engine.Keystroke, len(keys))
	for i := range keys {
		events[i] = engine.Keystroke{Key: keys[i : i+1], T: int64(i) * everyMs}
	}
	return events
}

func TestApplyWordsKeepsTheOldState(t *testing.T) {
	before := engine.NewWordsState([]string{"hi", "there"}, 0)
	for _, k := range wordKeys("ho t", 100) {
		before = engine.ApplyWords(before, k)
	}
	want := slices.Clone(before.Typed)

	for _, key := range []string{"h", " ", engine.Backspace} {
		engine.ApplyWords(before, engine.Keystroke{Key: key, T: 500})
		if !slices.Equal(before.Typed, want) {
			t.Fatalf("after %q the old state is %q, want %q", key, before.Typed, want)
		}
	}
}

func TestReplayWords(t *testing.T) {
	words := []string{"hi", "there"}

	t.Run("a finished test", func(t *testing.T) {
		s, err := engine.ReplayWords(words, 0, wordKeys("hi there", 100))
		if err != nil || !s.Finished {
			t.Errorf("finished = %v, err = %v, want a finished test", s.Finished, err)
		}
	})

	t.Run("an unfinished words test stays unfinished", func(t *testing.T) {
		s, err := engine.ReplayWords(words, 0, wordKeys("hi th", 100))
		if err != nil || s.Finished {
			t.Errorf("finished = %v, err = %v, want an unfinished test", s.Finished, err)
		}
	})

	t.Run("a timed test ends at its limit", func(t *testing.T) {
		s, err := engine.ReplayWords(words, 15_000, wordKeys("hi th", 3000))
		if err != nil || !s.Finished || s.Abandoned || s.DurationMs != 15_000 {
			t.Errorf("got %+v, err = %v, want a test that ended at 15000 ms", s, err)
		}
	})

	t.Run("keys after the end are refused", func(t *testing.T) {
		for name, run := range map[string]struct {
			limitMs int64
			events  []engine.Keystroke
		}{
			"words": {0, wordKeys("hi theres", 100)},
			"time":  {15_000, wordKeys("hi the", 4000)},
		} {
			if _, err := engine.ReplayWords(words, run.limitMs, run.events); !errors.Is(err, engine.ErrInvalidEvents) {
				t.Errorf("%s: err = %v, want %v", name, err, engine.ErrInvalidEvents)
			}
		}
	})

	t.Run("broken events are refused", func(t *testing.T) {
		if _, err := engine.ReplayWords(words, 0, nil); !errors.Is(err, engine.ErrInvalidEvents) {
			t.Errorf("err = %v, want %v", err, engine.ErrInvalidEvents)
		}
	})
}
