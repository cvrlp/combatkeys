package store

import "context"

type Profile struct {
	Player         Player
	TestsCompleted int
	SecondsTyping  int
	Best           []Result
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
	return Profile{
		Player:         p,
		TestsCompleted: int(totals.TestsCompleted),
		SecondsTyping:  int(totals.SecondsTyping),
		Best:           best,
	}, nil
}
