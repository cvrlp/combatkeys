package rating_test

import (
	"math"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/rating"
)

func checkRates(t *testing.T, racers []rating.Racer, want ...float64) {
	t.Helper()
	got := rating.Rate(racers)
	if len(got) != len(want) {
		t.Fatalf("Rate(%v) = %v, want %v", racers, got, want)
	}
	for i := range want {
		if math.IsNaN(got[i]) || math.Abs(got[i]-want[i]) > 0.01 {
			t.Errorf("Rate(%v) = %v, want %v", racers, got, want)
			return
		}
	}
}

func TestEvenPair(t *testing.T) {
	checkRates(t, []rating.Racer{{Rating: 1000, Position: 1}, {Rating: 1000, Position: 2}}, 1016, 984)
}

func TestUpset(t *testing.T) {
	checkRates(t, []rating.Racer{{Rating: 1200, Position: 2}, {Rating: 1000, Position: 1}}, 1175.69, 1024.31)
}

func TestThreeRacers(t *testing.T) {
	checkRates(t, []rating.Racer{
		{Rating: 1000, Position: 1}, {Rating: 1000, Position: 2}, {Rating: 1000, Position: 3},
	}, 1016, 1000, 984)
}

func TestOnlyTheOrderMatters(t *testing.T) {
	checkRates(t, []rating.Racer{{Rating: 1000, Position: 2}, {Rating: 1000, Position: 4}}, 1016, 984)
}

func TestNotFinishingLosesToEveryone(t *testing.T) {
	checkRates(t, []rating.Racer{
		{Rating: 1000}, {Rating: 1000, Position: 1}, {Rating: 1000, Position: 2},
	}, 984, 1016, 1000)
}

func TestTwoWhoDidntFinishTie(t *testing.T) {
	checkRates(t, []rating.Racer{{Rating: 1200}, {Rating: 1000}}, 1191.69, 1008.31)
}

func TestPointsAreOnlyMoved(t *testing.T) {
	racers := []rating.Racer{
		{Rating: 1520, Position: 3}, {Rating: 1000, Position: 1}, {Rating: 870.5}, {Rating: 1130, Position: 2},
	}
	before, after := 0.0, 0.0
	for i, r := range rating.Rate(racers) {
		before += racers[i].Rating
		after += r
		if change := math.Abs(r - racers[i].Rating); change == 0 || change > 32 {
			t.Errorf("racer %d moved by %v, want up to 32 points", i, change)
		}
	}
	if math.Abs(after-before) > 1e-9 {
		t.Errorf("the ratings add up to %v, want %v as before", after, before)
	}
}

func TestOneRacer(t *testing.T) {
	checkRates(t, []rating.Racer{{Rating: 1234.5, Position: 1}}, 1234.5)
	checkRates(t, nil)
}

func TestRateLeavesItsInputAlone(t *testing.T) {
	racers := []rating.Racer{{Rating: 1000, Position: 1}, {Rating: 1000, Position: 2}}
	rating.Rate(racers)
	if racers[0].Rating != 1000 || racers[1].Rating != 1000 {
		t.Errorf("Rate changed the racers it was given: %v", racers)
	}
}

func TestTitles(t *testing.T) {
	for _, tt := range []struct {
		rating float64
		shown  int
		title  rating.Title
	}{
		{-12, -12, rating.Keystarter},
		{899.4, 899, rating.Keystarter},
		{899.5, 900, rating.Typist},
		{rating.Start, 1000, rating.Typist},
		{1049.4, 1049, rating.Typist},
		{1049.6, 1050, rating.Wordsmith},
		{1249.4, 1249, rating.Wordsmith},
		{1250, 1250, rating.Typemaster},
		{1499.4, 1499, rating.Typemaster},
		{1500, 1500, rating.GodOfTyping},
		{2400, 2400, rating.GodOfTyping},
	} {
		if got := rating.Shown(tt.rating); got != tt.shown {
			t.Errorf("Shown(%v) = %d, want %d", tt.rating, got, tt.shown)
		}
		if got := rating.TitleOf(tt.rating); got != tt.title {
			t.Errorf("TitleOf(%v) = %q, want %q", tt.rating, got, tt.title)
		}
	}
}

func TestNextTitle(t *testing.T) {
	for _, tt := range []struct {
		rating float64
		want   rating.Goal
	}{
		{-12, rating.Goal{Title: rating.Typist, From: 750, Rating: 900}},
		{899.4, rating.Goal{Title: rating.Typist, From: 750, Rating: 900}},
		{899.5, rating.Goal{Title: rating.Wordsmith, From: 900, Rating: 1050}},
		{1187, rating.Goal{Title: rating.Typemaster, From: 1050, Rating: 1250}},
		{1499.4, rating.Goal{Title: rating.GodOfTyping, From: 1250, Rating: 1500}},
	} {
		if got, ok := rating.NextTitle(tt.rating); !ok || got != tt.want {
			t.Errorf("NextTitle(%v) = %+v, %v; want %+v", tt.rating, got, ok, tt.want)
		}
	}
	for _, top := range []float64{1499.5, 2400} {
		if got, ok := rating.NextTitle(top); ok {
			t.Errorf("NextTitle(%v) = %+v, want none above the top title", top, got)
		}
	}
}
