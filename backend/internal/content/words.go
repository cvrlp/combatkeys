package content

import (
	_ "embed"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

const (
	ModeTime  = "time"
	ModeWords = "words"
)

const wordsPerSecond = 7

var ErrUnknownTest = errors.New("unknown word test")

//go:embed words.txt
var wordsTXT string

var wordList = strings.Fields(wordsTXT)

var testLengths = map[string][]int{
	ModeTime:  {15, 30, 60},
	ModeWords: {10, 25, 50},
}

type WordTest struct {
	Mode   string
	Length int
	Seed   uint32
}

func WordList() []string {
	return slices.Clone(wordList)
}

func KnownWordTest(mode string, length int) bool {
	return slices.Contains(testLengths[mode], length)
}

func (t WordTest) Words() ([]string, error) {
	if !KnownWordTest(t.Mode, t.Length) {
		return nil, fmt.Errorf("%w: mode %q with length %d", ErrUnknownTest, t.Mode, t.Length)
	}
	count := t.Length
	if t.Mode == ModeTime {
		count *= wordsPerSecond
	}

	rng := rand.New(rand.NewPCG(uint64(t.Seed), 0))
	words := make([]string, 0, count)
	previous := ""
	for len(words) < count {
		word := wordList[rng.IntN(len(wordList))]
		if word == previous {
			continue
		}
		words = append(words, word)
		previous = word
	}
	return words, nil
}

func (t WordTest) LimitMs() int64 {
	if t.Mode != ModeTime {
		return 0
	}
	return int64(t.Length) * 1000
}
