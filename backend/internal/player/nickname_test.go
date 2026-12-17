package player

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateNickname(t *testing.T) {
	for _, name := range []string{"abc", "Swift_Otter-42", strings.Repeat("a", 20)} {
		if err := ValidateNickname(name); err != nil {
			t.Errorf("ValidateNickname(%q) = %v, want nil", name, err)
		}
	}
	for _, name := range []string{"", "ab", strings.Repeat("a", 21), "has space", "émile", "<b>hi</b>", "abc\n"} {
		if err := ValidateNickname(name); !errors.Is(err, ErrInvalidNickname) {
			t.Errorf("ValidateNickname(%q) = %v, want ErrInvalidNickname", name, err)
		}
	}
}

func TestRandomNicknameIsValid(t *testing.T) {
	for range 100 {
		name := RandomNickname()
		if err := ValidateNickname(name); err != nil {
			t.Fatalf("RandomNickname() = %q: %v", name, err)
		}
	}
}

func TestEveryWordPairMakesAValidNickname(t *testing.T) {
	for _, adjective := range adjectives {
		for _, animal := range warriors {
			name := adjective + animal + "99"
			if err := ValidateNickname(name); err != nil {
				t.Errorf("%q: %v", name, err)
			}
		}
	}
}

func TestValidateNicknameRefusesABlockedName(t *testing.T) {
	for _, name := range []string{"FUCK_you", "Big-Ass-42"} {
		if err := ValidateNickname(name); !errors.Is(err, ErrNameNotAllowed) {
			t.Errorf("ValidateNickname(%q) = %v, want ErrNameNotAllowed", name, err)
		}
	}
}
