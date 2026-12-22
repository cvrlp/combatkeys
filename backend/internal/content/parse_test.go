package content

import (
	"errors"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

func TestATextThatBreaksTheRulesIsRefused(t *testing.T) {
	_, err := parse([]byte(`[{"id": "fine", "body": "all good"}, {"id": "curly-quote", "body": "it’s not"}]`))
	if !errors.Is(err, engine.ErrInvalidText) {
		t.Fatalf("err = %v, want %v", err, engine.ErrInvalidText)
	}
	if !strings.Contains(err.Error(), "curly-quote") {
		t.Errorf("%q doesn't name the text", err)
	}
}

func TestAnEmptyListIsRefused(t *testing.T) {
	if texts, err := parse([]byte(`[]`)); err == nil {
		t.Errorf("loaded %v, want an error", texts)
	}
}
