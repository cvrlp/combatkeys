package rating

import "math"

const (
	Start          = 1000.0
	PlacementRaces = 10

	maxChange = 32.0
	spread    = 400.0
)

type Racer struct {
	Rating   float64
	Position int
}

func Rate(racers []Racer) []float64 {
	rated := make([]float64, len(racers))
	for i, me := range racers {
		surprise := 0.0
		for j, rival := range racers {
			if i != j {
				surprise += score(me, rival) - expectedScore(me, rival)
			}
		}
		rated[i] = me.Rating
		if rivals := len(racers) - 1; rivals > 0 {
			rated[i] += maxChange * surprise / float64(rivals)
		}
	}
	return rated
}

func score(me, rival Racer) float64 {
	switch {
	case me.Position == rival.Position:
		return 0.5
	case rival.Position == 0, me.Position != 0 && me.Position < rival.Position:
		return 1
	}
	return 0
}

func expectedScore(me, rival Racer) float64 {
	return 1 / (1 + math.Pow(10, (rival.Rating-me.Rating)/spread))
}

type Title string

const (
	Keystarter  Title = "keystarter"
	Typist      Title = "typist"
	Wordsmith   Title = "wordsmith"
	Typemaster  Title = "typemaster"
	GodOfTyping Title = "god_of_typing"
)

var bands = []struct {
	title Title
	from  int
}{
	{Keystarter, 750},
	{Typist, 900},
	{Wordsmith, 1050},
	{Typemaster, 1250},
	{GodOfTyping, 1500},
}

type Goal struct {
	Title  Title
	From   int
	Rating int
}

func Shown(rating float64) int {
	return int(math.Round(rating))
}

func TitleOf(rating float64) Title {
	return bands[bandOf(rating)].title
}

func NextTitle(rating float64) (Goal, bool) {
	band := bandOf(rating)
	if band == len(bands)-1 {
		return Goal{}, false
	}
	next := bands[band+1]
	return Goal{Title: next.title, From: bands[band].from, Rating: next.from}, true
}

func bandOf(rating float64) int {
	band := len(bands) - 1
	for band > 0 && Shown(rating) < bands[band].from {
		band--
	}
	return band
}
