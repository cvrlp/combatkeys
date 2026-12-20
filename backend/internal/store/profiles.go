package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

type Details struct{ Bio, GitHub, X, Website *string }

type RecentForm struct {
	Tests    int
	WPM      float64
	Accuracy float64
}

type Profile struct {
	Player         Player
	Details        Details
	TestsCompleted int
	SecondsTyping  int
	Best           []Result
	Recent         *RecentForm
	Places         []Place
	Race           RaceRecord
}

func (s *Store) Profile(ctx context.Context, name string) (Profile, error) {
	p, err := s.queries.AccountByName(ctx, name)
	if err != nil {
		return Profile{}, notFound(err)
	}
	totals, err := s.queries.ResultTotals(ctx, p.ID)
	if err != nil {
		return Profile{}, err
	}
	best, err := s.queries.BestResults(ctx, p.ID)
	if err != nil {
		return Profile{}, err
	}
	recent, err := s.queries.RecentForm(ctx, p.ID)
	if err != nil {
		return Profile{}, err
	}
	places, err := s.Places(ctx, p.ID)
	if err != nil {
		return Profile{}, err
	}
	race, err := s.raceRecord(ctx, p)
	if err != nil {
		return Profile{}, err
	}
	profile := Profile{
		Player:         p,
		Details:        Details{Bio: p.Bio, GitHub: p.Github, X: p.XUsername, Website: p.Website},
		TestsCompleted: int(totals.TestsCompleted),
		SecondsTyping:  int(totals.SecondsTyping),
		Best:           best,
		Places:         places,
		Race:           race,
	}
	if recent.Tests > 0 {
		profile.Recent = &RecentForm{Tests: int(recent.Tests), WPM: recent.Wpm, Accuracy: recent.Accuracy}
	}
	return profile, nil
}

func (s *Store) SetDetails(ctx context.Context, playerID uuid.UUID, d Details) error {
	n, err := s.queries.SetDetails(ctx, dbgen.SetDetailsParams{
		ID:        playerID,
		Bio:       d.Bio,
		Github:    d.GitHub,
		XUsername: d.X,
		Website:   d.Website,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ClearDetails(ctx context.Context, username string) error {
	n, err := s.queries.ClearDetails(ctx, username)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
