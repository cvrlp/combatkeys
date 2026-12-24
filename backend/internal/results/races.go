package results

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/cheat"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const ratedKind = "public"

func (s *Service) SaveRace(ctx context.Context, r store.NewRace) error {
	r.Participants = slices.Clone(r.Participants)
	for i, p := range r.Participants {
		if !p.Ghost && p.Position > 0 {
			r.Participants[i].Checks = new(check(p.Events, p.Stats.DurationMs))
		}
	}
	if r.Kind != ratedKind {
		return s.store.SaveRace(ctx, r, nil)
	}
	return s.store.SaveRace(ctx, r, func(current map[uuid.UUID]float64) []store.NewRating {
		return rate(r.Participants, current)
	})
}

func rate(participants []store.NewRaceParticipant, current map[uuid.UUID]float64) []store.NewRating {
	var changes []store.NewRating
	var racers []rating.Racer
	for _, p := range participants {
		before, rated := current[p.PlayerID]
		if !rated || p.Position > 0 && p.Checks.Verdict != string(cheat.Passed) {
			continue
		}
		changes = append(changes, store.NewRating{PlayerID: p.PlayerID, Won: p.Position == 1})
		racers = append(racers, rating.Racer{Rating: before, Position: p.Position})
	}
	if len(racers) < 2 {
		return nil
	}
	for i, after := range rating.Rate(racers) {
		changes[i].Rating = after
	}
	return changes
}
