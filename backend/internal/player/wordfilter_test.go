package player

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestBlocked(t *testing.T) {
	blocked := []string{
		"fuck", "FUCK", "FuCk", "xXfuckXx",
		"f.u.c.k", "f_u-c.k",
		"5h1t", "sh1tTyper", "s1ut",
		"BigAss", "Big.Ass", "ass99", "Ass42King", "a55", "a.s.s", "my-ass", "DickHead7",
	}
	for _, name := range blocked {
		if !Blocked(name) {
			t.Errorf("Blocked(%q) = false, want true", name)
		}
	}
	allowed := []string{
		"class", "Assassin", "computation", "bass", "Classy",
		"therapist", "Scrape", "Dickens", "Hancock", "Cocoon", "petite", "petition",
		"Fukuoka", "Arsenal", "Analyst", "Pakistan", "spicy", "Grapes", "raccoon",
	}
	for _, name := range allowed {
		if Blocked(name) {
			t.Errorf("Blocked(%q) = true, want false", name)
		}
	}
}

func TestNoRandomGuestNameIsBlocked(t *testing.T) {
	for _, adjective := range adjectives {
		for _, warrior := range warriors {
			for n := range 100 {
				if name := fmt.Sprintf("%s%s%02d", adjective, warrior, n); Blocked(name) {
					t.Errorf("Blocked(%q) = true, want every random guest name allowed", name)
				}
			}
		}
	}
}

func TestTheListsAreWellFormed(t *testing.T) {
	entry := regexp.MustCompile(`^[a-z]{3,}$`)
	seen := map[string]string{}
	for list, text := range map[string]string{"blocked_anywhere.txt": blockedAnywhereTXT, "blocked_words.txt": blockedWordsTXT} {
		lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
		if len(lines) < 20 {
			t.Errorf("%s has %d entries, want a real list", list, len(lines))
		}
		for _, line := range lines {
			if !entry.MatchString(line) {
				t.Errorf("%s: %q isn't three or more lowercase letters", list, line)
			}
			if other, ok := seen[line]; ok {
				t.Errorf("%q is in %s and again in %s", line, other, list)
			}
			seen[line] = list
		}
	}
}
