package engine_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

type consistencyCase struct {
	Name       string             `json:"name"`
	Events     []engine.Keystroke `json:"events"`
	DurationMs int64              `json:"durationMs"`
	Expected   struct {
		Consistency float64 `json:"consistency"`
	} `json:"expected"`
}

func loadConsistencyCases(t *testing.T) []consistencyCase {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(conformanceDir, "consistency", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 8 {
		t.Fatalf("found %d consistency cases, want at least 8", len(files))
	}

	cases := make([]consistencyCase, 0, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		var c consistencyCase
		if err := decoder.Decode(&c); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		cases = append(cases, c)
	}
	return cases
}

func TestConsistencyConformance(t *testing.T) {
	for _, c := range loadConsistencyCases(t) {
		t.Run(c.Name, func(t *testing.T) {
			checkClose(t, "consistency", engine.Consistency(c.Events, c.DurationMs), c.Expected.Consistency)
		})
	}
}
