package content_test

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

func TestWordList(t *testing.T) {
	plain := regexp.MustCompile(`^[a-z]{2,}$`)
	list := content.WordList()
	if len(list) < 250 {
		t.Errorf("the list has %d words, want at least 250", len(list))
	}
	seen := make(map[string]bool)
	for _, word := range list {
		if !plain.MatchString(word) {
			t.Errorf("%q isn't two or more lowercase letters", word)
		}
		if seen[word] {
			t.Errorf("%q appears twice", word)
		}
		seen[word] = true
	}
}

func TestWordTestSizes(t *testing.T) {
	for _, c := range []struct {
		mode    string
		length  int
		words   int
		limitMs int64
	}{
		{content.ModeTime, 15, 105, 15_000},
		{content.ModeTime, 30, 210, 30_000},
		{content.ModeTime, 60, 420, 60_000},
		{content.ModeWords, 10, 10, 0},
		{content.ModeWords, 25, 25, 0},
		{content.ModeWords, 50, 50, 0},
	} {
		test := content.WordTest{Mode: c.mode, Length: c.length, Seed: 7}
		words, err := test.Words()
		if err != nil || len(words) != c.words {
			t.Errorf("%s %d: %d words, err = %v, want %d words", c.mode, c.length, len(words), err, c.words)
		}
		if got := test.LimitMs(); got != c.limitMs {
			t.Errorf("%s %d: limit %d ms, want %d", c.mode, c.length, got, c.limitMs)
		}
	}
}

func TestUnknownWordTests(t *testing.T) {
	for _, test := range []content.WordTest{
		{Mode: content.ModeTime, Length: 45},
		{Mode: content.ModeTime, Length: 10},
		{Mode: content.ModeWords, Length: 60},
		{Mode: "zen", Length: 15},
		{},
	} {
		if _, err := test.Words(); !errors.Is(err, content.ErrUnknownTest) {
			t.Errorf("%+v: err = %v, want %v", test, err, content.ErrUnknownTest)
		}
	}
}

func TestASeedAlwaysGivesTheSameWords(t *testing.T) {
	words, err := content.WordTest{Mode: content.ModeWords, Length: 10, Seed: 1}.Words()
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Fields("people bottom she always send often talk party get child")
	if !slices.Equal(words, want) {
		t.Errorf("seed 1 gives %q, want %q", words, want)
	}

	other, err := content.WordTest{Mode: content.ModeWords, Length: 10, Seed: 2}.Words()
	if err != nil {
		t.Fatal(err)
	}
	if slices.Equal(words, other) {
		t.Errorf("seeds 1 and 2 both give %q", words)
	}
}

func TestWordsAcrossSeeds(t *testing.T) {
	const minute = 60
	for seed := range uint32(1000) {
		words, err := content.WordTest{Mode: content.ModeTime, Length: minute, Seed: seed}.Words()
		if err != nil {
			t.Fatal(err)
		}
		for i := 1; i < len(words); i++ {
			if words[i] == words[i-1] {
				t.Fatalf("seed %d: %q comes twice in a row", seed, words[i])
			}
		}
		if chars := len(strings.Join(words, " ")); chars < engine.MaxPlausibleWPM*5 {
			t.Fatalf("seed %d: %d characters, so someone at %d WPM would run out", seed, chars, engine.MaxPlausibleWPM)
		}
	}
}
