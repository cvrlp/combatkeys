package engine

import (
	"fmt"
	"slices"
	"strings"
)

const WordsRulesVersion = 2

const (
	MaxExtraChars = 10
	MaxIdleMs     = 5000
)

type WordsState struct {
	Words             []string
	LimitMs           int64
	Typed             []string
	Finished          bool
	Abandoned         bool
	TotalKeystrokes   int
	CorrectKeystrokes int
	DurationMs        int64
}

func NewWordsState(words []string, limitMs int64) WordsState {
	return WordsState{Words: words, LimitMs: limitMs, Typed: []string{""}}
}

func ApplyWords(s WordsState, k Keystroke) WordsState {
	if s.Finished {
		return s
	}
	if s.LimitMs > 0 && k.T >= s.LimitMs {
		return TimeUp(s)
	}
	s.DurationMs = k.T

	switch k.Key {
	case Backspace:
		return s.eraseLetter()
	case " ":
		return s.endWord()
	default:
		return s.addLetter(k.Key)
	}
}

func TimeUp(s WordsState) WordsState {
	if s.Finished || s.LimitMs == 0 {
		return s
	}
	s.Finished = true
	s.Abandoned = s.LimitMs-s.DurationMs > MaxIdleMs
	s.DurationMs = s.LimitMs
	return s
}

func (s WordsState) eraseLetter() WordsState {
	i := s.current()
	if typed := s.Typed[i]; typed != "" {
		return s.withCurrent(typed[:len(typed)-1])
	}
	if i > 0 && s.Typed[i-1] != s.Words[i-1] {
		s.Typed = slices.Clone(s.Typed[:i])
	}
	return s
}

func (s WordsState) endWord() WordsState {
	i := s.current()
	if s.Typed[i] == "" || (s.onLastWord() && s.LimitMs > 0) {
		return s
	}
	s = s.countKey(len(s.Typed[i]) == len(s.Words[i]))
	if s.onLastWord() {
		s.Finished = true
		return s
	}
	s.Typed = append(slices.Clone(s.Typed), "")
	return s
}

func (s WordsState) addLetter(letter string) WordsState {
	word, typed := s.Words[s.current()], s.Typed[s.current()]
	s = s.countKey(len(typed) < len(word) && letter == word[len(typed):len(typed)+1])
	if len(typed) < len(word)+MaxExtraChars {
		typed += letter
	}
	s = s.withCurrent(typed)
	s.Finished = s.onLastWord() && s.LimitMs == 0 && typed == word
	return s
}

func (s WordsState) current() int {
	return len(s.Typed) - 1
}

func (s WordsState) onLastWord() bool {
	return len(s.Typed) == len(s.Words)
}

func (s WordsState) withCurrent(typed string) WordsState {
	s.Typed = slices.Clone(s.Typed)
	s.Typed[s.current()] = typed
	return s
}

func (s WordsState) countKey(correct bool) WordsState {
	s.TotalKeystrokes++
	if correct {
		s.CorrectKeystrokes++
	}
	return s
}

func ComputeWordsStats(s WordsState) Stats {
	progress := ratio(s.current(), len(s.Words))
	if s.Finished {
		progress = 1
	}
	return Stats{
		DurationMs: s.DurationMs,
		WPM:        wordsPerMinute(s.scoredChars(), s.DurationMs),
		RawWPM:     wordsPerMinute(s.TotalKeystrokes, s.DurationMs),
		Accuracy:   ratio(s.CorrectKeystrokes, s.TotalKeystrokes),
		Progress:   progress,
	}
}

func (s WordsState) scoredChars() int {
	i := s.current()
	chars := 0
	if strings.HasPrefix(s.Words[i], s.Typed[i]) {
		chars = len(s.Typed[i])
	}
	for j, typed := range s.Typed[:i] {
		if typed == s.Words[j] {
			chars += len(typed) + 1
		}
	}
	return chars
}

func ReplayWords(words []string, limitMs int64, events []Keystroke) (WordsState, error) {
	if err := ValidateEvents(events); err != nil {
		return WordsState{}, err
	}
	s := NewWordsState(words, limitMs)
	for i, e := range events {
		if s.Finished {
			return WordsState{}, fmt.Errorf("%w: event %d comes after the test was finished", ErrInvalidEvents, i)
		}
		s = ApplyWords(s, e)
	}
	return TimeUp(s), nil
}
