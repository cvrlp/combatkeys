package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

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

type NewRating struct {
	PlayerID uuid.UUID
	Rating   float64
	Won      bool
}

type RateRace func(current map[uuid.UUID]float64) []NewRating

func lockRatings(ctx context.Context, q *dbgen.Queries, participants []NewRaceParticipant) (map[uuid.UUID]float64, error) {
	var ids []uuid.UUID
	for _, p := range participants {
		if !p.Ghost {
			ids = append(ids, p.PlayerID)
		}
	}
	rows, err := q.LockRatings(ctx, ids)
	if err != nil {
		return nil, err
	}
	current := make(map[uuid.UUID]float64, len(rows))
	for _, row := range rows {
		current[row.ID] = row.RaceRating
	}
	return current, nil
}

func saveRatings(ctx context.Context, q *dbgen.Queries, raceID uuid.UUID, before map[uuid.UUID]float64, changes []NewRating) error {
	for _, c := range changes {
		err := q.SetRating(ctx, dbgen.SetRatingParams{PlayerID: c.PlayerID, Rating: c.Rating, Won: c.Won})
		if err != nil {
			return err
		}
		err = q.RecordRatingChange(ctx, dbgen.RecordRatingChangeParams{
			RaceID:       raceID,
			PlayerID:     c.PlayerID,
			RatingBefore: before[c.PlayerID],
			RatingAfter:  c.Rating,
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
