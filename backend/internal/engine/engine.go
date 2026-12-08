package engine

const RulesVersion = 1

const MaxWrongChars = 10

const Backspace = "Backspace"

type Keystroke struct {
	Key string `json:"key"`
	T   int64  `json:"t"`
}

type State struct {
	Text              string
	CorrectLength     int
	Wrong             string
	Finished          bool
	TotalKeystrokes   int
	CorrectKeystrokes int
	DurationMs        int64
}

type Stats struct {
	DurationMs int64   `json:"durationMs"`
	WPM        float64 `json:"wpm"`
	RawWPM     float64 `json:"rawWpm"`
	Accuracy   float64 `json:"accuracy"`
	Progress   float64 `json:"progress"`
}

func NewState(text string) State {
	return State{Text: text}
}

func Apply(s State, k Keystroke) State {
	if s.Finished {
		return s
	}
	s.DurationMs = k.T

	if k.Key == Backspace {
		if s.Wrong != "" {
			s.Wrong = s.Wrong[:len(s.Wrong)-1]
		}
		return s
	}

	s.TotalKeystrokes++
	if s.Wrong == "" && s.CorrectLength < len(s.Text) &&
		k.Key == s.Text[s.CorrectLength:s.CorrectLength+1] {
		s.CorrectLength++
		s.CorrectKeystrokes++
		s.Finished = s.CorrectLength == len(s.Text)
		return s
	}

	if len(s.Wrong) < MaxWrongChars {
		s.Wrong += k.Key
	}
	return s
}

func ComputeStats(s State) Stats {
	return Stats{
		DurationMs: s.DurationMs,
		WPM:        wordsPerMinute(s.CorrectLength, s.DurationMs),
		RawWPM:     wordsPerMinute(s.TotalKeystrokes, s.DurationMs),
		Accuracy:   ratio(s.CorrectKeystrokes, s.TotalKeystrokes),
		Progress:   ratio(s.CorrectLength, len(s.Text)),
	}
}

func wordsPerMinute(chars int, durationMs int64) float64 {
	if durationMs == 0 {
		return 0
	}
	return float64(chars) / 5 / (float64(durationMs) / 60_000)
}

func ratio(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole)
}
