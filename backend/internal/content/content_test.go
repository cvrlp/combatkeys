package content_test

import (
	"regexp"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

var slug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestLoad(t *testing.T) {
	texts, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) < 10 {
		t.Fatalf("loaded %d texts, want at least 10", len(texts))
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

		if err := engine.ValidateText(text.Body); err != nil {
			t.Errorf("%s: %v", text.ID, err)
		}
		if n := len(text.Body); n < 100 || n > 500 {
			t.Errorf("%s: body is %d characters, want 100-500", text.ID, n)
		}
		if text.Source == "" {
			t.Errorf("%s: no source", text.ID)
		}
		if text.License != "public-domain" && text.License != "original" {
			t.Errorf("%s: license %q, want public-domain or original", text.ID, text.License)
		}
	}
}
