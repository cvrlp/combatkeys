package engine_test

import (
	"errors"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

func TestValidateText(t *testing.T) {
	for _, text := range []string{"a", "hello world", "It's 5 o'clock!", "tilde ~"} {
		if err := engine.ValidateText(text); err != nil {
			t.Errorf("ValidateText(%q) = %v, want nil", text, err)
		}
	}
	for _, text := range []string{"", " lead", "trail ", "two  spaces", "tab\there", "line\nbreak", "del\x7f", "café", "curly ’"} {
		if err := engine.ValidateText(text); !errors.Is(err, engine.ErrInvalidText) {
			t.Errorf("ValidateText(%q) = %v, want ErrInvalidText", text, err)
		}
	}
}
