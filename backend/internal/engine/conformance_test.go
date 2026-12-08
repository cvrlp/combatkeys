package engine_test

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

const conformanceDir = "../../../spec/conformance"

const tolerance = 0.01

type exactFields struct {
	CorrectLength     int    `json:"correctLength"`
	Wrong             string `json:"wrong"`
	Finished          bool   `json:"finished"`
	TotalKeystrokes   int    `json:"totalKeystrokes"`
	CorrectKeystrokes int    `json:"correctKeystrokes"`
	DurationMs        int64  `json:"durationMs"`
}

type conformanceCase struct {
	Name         string             `json:"name"`
	RulesVersion int                `json:"rulesVersion"`
	Text         string             `json:"text"`
	Events       []engine.Keystroke `json:"events"`
	Expected     struct {
		exactFields
		WPM      float64 `json:"wpm"`
		RawWPM   float64 `json:"rawWpm"`
		Accuracy float64 `json:"accuracy"`
		Progress float64 `json:"progress"`
	} `json:"expected"`
}

func loadCases(t *testing.T) []conformanceCase {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(conformanceDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 8 {
		t.Fatalf("found %d conformance cases in %s, want at least 8", len(files), conformanceDir)
	}

	cases := make([]conformanceCase, 0, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		var c conformanceCase
		if err := decoder.Decode(&c); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		cases = append(cases, c)
	}
	return cases
}

func TestConformance(t *testing.T) {
	for _, c := range loadCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			if c.RulesVersion != engine.RulesVersion {
				t.Fatalf("rulesVersion = %d, want %d", c.RulesVersion, engine.RulesVersion)
			}

			s := engine.NewState(c.Text)
			for _, k := range c.Events {
				s = engine.Apply(s, k)
			}
			stats := engine.ComputeStats(s)

			got := exactFields{
				CorrectLength:     s.CorrectLength,
				Wrong:             s.Wrong,
				Finished:          s.Finished,
				TotalKeystrokes:   s.TotalKeystrokes,
				CorrectKeystrokes: s.CorrectKeystrokes,
				DurationMs:        stats.DurationMs,
			}
			if got != c.Expected.exactFields {
				t.Errorf("state:\n got %+v\nwant %+v", got, c.Expected.exactFields)
			}

			checkClose(t, "wpm", stats.WPM, c.Expected.WPM)
			checkClose(t, "rawWpm", stats.RawWPM, c.Expected.RawWPM)
			checkClose(t, "accuracy", stats.Accuracy, c.Expected.Accuracy)
			checkClose(t, "progress", stats.Progress, c.Expected.Progress)
		})
	}
}

func checkClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s = %.4f, want %.4f (within %.2f)", name, got, want, tolerance)
	}
}
