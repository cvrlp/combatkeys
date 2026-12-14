package engine_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

type wordsCase struct {
	Name         string             `json:"name"`
	RulesVersion int                `json:"rulesVersion"`
	Words        []string           `json:"words"`
	LimitMs      int64              `json:"limitMs"`
	Events       []engine.Keystroke `json:"events"`
	Expected     struct {
		Typed             []string `json:"typed"`
		Finished          bool     `json:"finished"`
		Abandoned         bool     `json:"abandoned"`
		TotalKeystrokes   int      `json:"totalKeystrokes"`
		CorrectKeystrokes int      `json:"correctKeystrokes"`
		DurationMs        int64    `json:"durationMs"`
		WPM               float64  `json:"wpm"`
		RawWPM            float64  `json:"rawWpm"`
		Accuracy          float64  `json:"accuracy"`
		Progress          float64  `json:"progress"`
	} `json:"expected"`
}

func loadWordsCases(t *testing.T) []wordsCase {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(conformanceDir, "words", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 16 {
		t.Fatalf("found %d word cases, want at least 16", len(files))
	}

	cases := make([]wordsCase, 0, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		var c wordsCase
		if err := decoder.Decode(&c); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		cases = append(cases, c)
	}
	return cases
}

func TestWordsConformance(t *testing.T) {
	for _, c := range loadWordsCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			if c.RulesVersion != engine.WordsRulesVersion {
				t.Fatalf("rulesVersion = %d, want %d", c.RulesVersion, engine.WordsRulesVersion)
			}

			s := engine.NewWordsState(c.Words, c.LimitMs)
			for _, k := range c.Events {
				s = engine.ApplyWords(s, k)
			}
			s = engine.TimeUp(s)
			stats := engine.ComputeWordsStats(s)

			if !slices.Equal(s.Typed, c.Expected.Typed) {
				t.Errorf("typed = %q, want %q", s.Typed, c.Expected.Typed)
			}
			if s.Finished != c.Expected.Finished || s.Abandoned != c.Expected.Abandoned {
				t.Errorf("finished, abandoned = %v, %v, want %v, %v", s.Finished, s.Abandoned, c.Expected.Finished, c.Expected.Abandoned)
			}
			if s.TotalKeystrokes != c.Expected.TotalKeystrokes || s.CorrectKeystrokes != c.Expected.CorrectKeystrokes {
				t.Errorf("total, correct = %d, %d, want %d, %d", s.TotalKeystrokes, s.CorrectKeystrokes, c.Expected.TotalKeystrokes, c.Expected.CorrectKeystrokes)
			}
			if stats.DurationMs != c.Expected.DurationMs {
				t.Errorf("durationMs = %d, want %d", stats.DurationMs, c.Expected.DurationMs)
			}
			checkClose(t, "wpm", stats.WPM, c.Expected.WPM)
			checkClose(t, "rawWpm", stats.RawWPM, c.Expected.RawWPM)
			checkClose(t, "accuracy", stats.Accuracy, c.Expected.Accuracy)
			checkClose(t, "progress", stats.Progress, c.Expected.Progress)
		})
	}
}
