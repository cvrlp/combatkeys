package store

import (
	"context"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/cheat"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const ratedKind = "public"

func lockRatings(ctx context.Context, q *dbgen.Queries, r NewRace) (map[uuid.UUID]float64, error) {
	if r.Kind != ratedKind {
		return nil, nil
	}
	var ids []uuid.UUID
	for _, p := range r.Participants {
		if !p.Ghost {
			ids = append(ids, p.PlayerID)
		}
	}
	rows, err := q.LockRatings(ctx, ids)
	if err != nil {
		return nil, err
	}
	ratings := make(map[uuid.UUID]float64, len(rows))
	for _, row := range rows {
		ratings[row.ID] = row.RaceRating
	}
	return ratings, nil
}

func rateRace(ctx context.Context, q *dbgen.Queries, raceID uuid.UUID, participants []checkedParticipant, ratings map[uuid.UUID]float64) error {
	var ids []uuid.UUID
	var racers []rating.Racer
	for _, p := range participants {
		current, rated := ratings[p.PlayerID]
		if !rated || p.Position > 0 && p.verdict != cheat.Passed {
			continue
		}
		ids = append(ids, p.PlayerID)
		racers = append(racers, rating.Racer{Rating: current, Position: p.Position})
	}
	if len(racers) < 2 {
		return nil
	}

	for i, updated := range rating.Rate(racers) {
		err := q.SetRating(ctx, dbgen.SetRatingParams{PlayerID: ids[i], Rating: updated, Won: racers[i].Position == 1})
		if err != nil {
			return err
		}
		err = q.RecordRatingChange(ctx, dbgen.RecordRatingChangeParams{
			RaceID:       raceID,
			PlayerID:     ids[i],
			RatingBefore: racers[i].Rating,
			RatingAfter:  updated,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
