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

func Shown(rating float64) int {
	return int(math.Round(rating))
}

func TitleOf(rating float64) Title {
	switch shown := Shown(rating); {
	case shown >= 1500:
		return GodOfTyping
	case shown >= 1250:
		return Typemaster
	case shown >= 1050:
		return Wordsmith
	case shown >= 900:
		return Typist
	}
	return Keystarter
}
