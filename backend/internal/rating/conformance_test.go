package rating_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/rating"
)

const cutoffsFile = "../../../spec/conformance/ranks/cutoffs.json"

type cutoffs struct {
	Start          float64 `json:"start"`
	PlacementRaces int     `json:"placementRaces"`
	Ranks          []struct {
		Title rating.Title `json:"title"`
		From  *float64     `json:"from"`
	} `json:"ranks"`
}

func TestRankCutoffsConformance(t *testing.T) {
	data, err := os.ReadFile(cutoffsFile)
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var want cutoffs
	if err := decoder.Decode(&want); err != nil {
		t.Fatal(err)
	}

	if want.Start != rating.Start {
		t.Errorf("start = %v, want %v", rating.Start, want.Start)
	}
	if want.PlacementRaces != rating.PlacementRaces {
		t.Errorf("placement races = %d, want %d", rating.PlacementRaces, want.PlacementRaces)
	}
	if len(want.Ranks) < 2 || want.Ranks[0].From != nil {
		t.Fatalf("ranks = %+v, want the lowest first, without a cutoff", want.Ranks)
	}
	title := rating.TitleOf(-1000)
	if title != want.Ranks[0].Title {
		t.Errorf("lowest title = %q, want %q", title, want.Ranks[0].Title)
	}
	for _, rank := range want.Ranks[1:] {
		if rank.From == nil {
			t.Fatalf("%s has no cutoff", rank.Title)
		}
		next, ok := rating.NextTitle(*rank.From - 1)
		if !ok || next.Title != rank.Title || float64(next.Rating) != *rank.From {
			t.Errorf("after %q comes %+v, want %q from %v", title, next, rank.Title, *rank.From)
		}
		title = rating.TitleOf(*rank.From)
		if title != rank.Title {
			t.Errorf("TitleOf(%v) = %q, want %q", *rank.From, title, rank.Title)
		}
	}
	if next, ok := rating.NextTitle(*want.Ranks[len(want.Ranks)-1].From); ok {
		t.Errorf("the highest rank is followed by %+v", next)
	}
}
