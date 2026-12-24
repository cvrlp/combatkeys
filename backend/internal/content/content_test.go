package content_test

import (
	"regexp"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/content"
)

var (
	slug     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	original = regexp.MustCompile(`^[A-Z][a-z ]+, written for CombatKeys$`)
	borrowed = regexp.MustCompile(`^.+, .+ \(https://(www\.gutenberg\.org/ebooks/\d+|en\.wikisource\.org/wiki/[^\s()]+)\)$`)
)

func TestLoad(t *testing.T) {
	texts, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) < 100 {
		t.Fatalf("loaded %d texts, want at least 100", len(texts))
	}

	seen := make(map[string]bool)
	for _, text := range texts {
		if !slug.MatchString(text.ID) {
			t.Errorf("id %q is not a lowercase slug", text.ID)
		}
		if seen[text.ID] {
			t.Errorf("id %q appears twice", text.ID)
		}
		seen[text.ID] = true

		if n := len(text.Body); n < 100 || n > 500 {
			t.Errorf("%s: body is %d characters, want 100-500", text.ID, n)
		}
		switch text.License {
		case "public-domain":
			if !borrowed.MatchString(text.Source) {
				t.Errorf("%s: source %q doesn't say who made it and where to find it", text.ID, text.Source)
			}
		case "original":
			if !original.MatchString(text.Source) {
				t.Errorf("%s: source %q doesn't say it was written for CombatKeys", text.ID, text.Source)
			}
		default:
			t.Errorf("%s: license %q, want public-domain or original", text.ID, text.License)
		}
	}
}
