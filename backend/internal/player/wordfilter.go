package player

import (
	_ "embed"
	"strings"
	"unicode"
)

//go:embed blocked_anywhere.txt
var blockedAnywhereTXT string

//go:embed blocked_words.txt
var blockedWordsTXT string

var (
	blockedAnywhere = strings.Fields(blockedAnywhereTXT)
	blockedWords    = toSet(strings.Fields(blockedWordsTXT))
)

var leetReadings = []*strings.Replacer{
	strings.NewReplacer("0", "o", "1", "i", "3", "e", "4", "a", "5", "s", "7", "t", "8", "b"),
	strings.NewReplacer("0", "o", "1", "l", "3", "e", "4", "a", "5", "s", "7", "t", "8", "b"),
}

var separators = strings.NewReplacer("_", "", ".", "", "-", "")

func Blocked(name string) bool {
	joined := strings.ToLower(separators.Replace(name))
	for _, leet := range leetReadings {
		plain := leet.Replace(joined)
		for _, entry := range blockedAnywhere {
			if strings.Contains(plain, entry) {
				return true
			}
		}
	}
	for _, word := range append(words(name), joined) {
		for _, reading := range readings(word) {
			if blockedWords[reading] {
				return true
			}
		}
	}
	return false
}

func BlockedText(text string) bool {
	for _, word := range strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if Blocked(word) {
			return true
		}
	}
	return false
}

func words(name string) []string {
	var b strings.Builder
	for i := range len(name) {
		c := name[i]
		if i > 0 && isUpper(c) && (isLower(name[i-1]) || isDigit(name[i-1])) {
			b.WriteByte(' ')
		}
		if c == '_' || c == '.' || c == '-' {
			c = ' '
		}
		b.WriteByte(c)
	}
	return strings.Fields(b.String())
}

func readings(word string) []string {
	lower := strings.ToLower(word)
	var out []string
	for _, leet := range leetReadings {
		out = append(out, trimDigits(leet.Replace(lower)), leet.Replace(trimDigits(lower)))
	}
	return out
}

func trimDigits(s string) string {
	return strings.Trim(s, "0123456789")
}

func isUpper(c byte) bool { return 'A' <= c && c <= 'Z' }
func isLower(c byte) bool { return 'a' <= c && c <= 'z' }
func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func toSet(entries []string) map[string]bool {
	set := make(map[string]bool, len(entries))
	for _, e := range entries {
		set[e] = true
	}
	return set
}
