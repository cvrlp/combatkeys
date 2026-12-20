package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/cvrlp/combatkeys/backend/internal/cheat"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const ratedKind = "public"

type RaceEntry struct {
	Rank       int
	Name       string
	Rating     float64
	Races      int
	Wins       int
	AverageWPM *float64
}

type RaceRecord struct {
	Rating float64
	Races  int
	Wins   int
	Rank   *int
}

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

func (s *Store) RaceLeaderboard(ctx context.Context, offset, limit int) ([]RaceEntry, error) {
	rows, err := s.queries.RaceLeaderboard(ctx, dbgen.RaceLeaderboardParams{
		MinRaces:   rating.PlacementRaces,
		MaxEntries: int32(limit),
		Skip:       int32(offset),
	})
	if err != nil {
		return nil, err
	}
	entries := make([]RaceEntry, len(rows))
	for i, r := range rows {
		entries[i] = RaceEntry{
			Rank:   int(r.Rank),
			Name:   r.Name,
			Rating: r.RaceRating,
			Races:  int(r.RatedRaces),
			Wins:   int(r.RaceWins),
		}
		if r.CleanRaces > 0 {
			entries[i].AverageWPM = &r.AverageWpm
		}
	}
	return entries, nil
}

func (s *Store) raceRecord(ctx context.Context, p Player) (RaceRecord, error) {
	record := RaceRecord{Rating: p.RaceRating, Races: int(p.RatedRaces), Wins: int(p.RaceWins)}
	rank, err := s.queries.RaceRank(ctx, dbgen.RaceRankParams{PlayerID: p.ID, MinRaces: rating.PlacementRaces})
	if errors.Is(err, pgx.ErrNoRows) {
		return record, nil
	}
	if err != nil {
		return RaceRecord{}, err
	}
	record.Rank = new(int(rank))
	return record, nil
}
