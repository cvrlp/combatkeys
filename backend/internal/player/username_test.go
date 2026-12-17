package player

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateUsername(t *testing.T) {
	for _, name := range []string{"ann", "Ann.Lee", "_x_", "a-b", "ann.", strings.Repeat("a", 16)} {
		if err := ValidateUsername(name); err != nil {
			t.Errorf("ValidateUsername(%q) = %v, want nil", name, err)
		}
	}
	for _, name := range []string{"", "ab", strings.Repeat("a", 17), ".ann", "ann!", "an n", "émile", "ann\n"} {
		if err := ValidateUsername(name); !errors.Is(err, ErrInvalidUsername) {
			t.Errorf("ValidateUsername(%q) = %v, want ErrInvalidUsername", name, err)
		}
	}
	for _, name := range []string{"Big.Ass", "sh1t"} {
		if err := ValidateUsername(name); !errors.Is(err, ErrNameNotAllowed) {
			t.Errorf("ValidateUsername(%q) = %v, want ErrNameNotAllowed", name, err)
		}
	}
}
