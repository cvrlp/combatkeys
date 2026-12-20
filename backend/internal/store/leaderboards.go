package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const MinTypingMs = 1_800_000

type LeaderboardQuery struct {
	Mode   string
	Length int
	Since  *time.Time
	Offset int
	Limit  int
}

type LeaderboardEntry struct {
	Rank   int
	Name   string
	Result Result
}

type Place struct {
	Mode   string
	Length int
	Rank   int
}

type RecentEntry struct {
	Name   string
	Result Result
}

func (s *Store) Leaderboard(ctx context.Context, q LeaderboardQuery) ([]LeaderboardEntry, error) {
	rows, err := s.queries.Leaderboard(ctx, dbgen.LeaderboardParams{
		Mode:        q.Mode,
		Length:      int32(q.Length),
		Since:       q.Since,
		MinTypingMs: MinTypingMs,
		MaxEntries:  int32(q.Limit),
		Skip:        int32(q.Offset),
	})
	if err != nil {
		return nil, err
	}
	entries := make([]LeaderboardEntry, len(rows))
	for i, r := range rows {
		entries[i] = LeaderboardEntry{Rank: int(r.Rank), Name: r.Name, Result: r.Result}
	}
	return entries, nil
}

func (s *Store) Places(ctx context.Context, playerID uuid.UUID) ([]Place, error) {
	rows, err := s.queries.Places(ctx, dbgen.PlacesParams{PlayerID: playerID, MinTypingMs: MinTypingMs})
	if err != nil {
		return nil, err
	}
	places := make([]Place, len(rows))
	for i, r := range rows {
		places[i] = Place{Mode: r.Mode, Length: int(r.Length), Rank: int(r.Rank)}
	}
	return places, nil
}

func (s *Store) RecentEntries(ctx context.Context, limit int) ([]RecentEntry, error) {
	rows, err := s.queries.RecentEntries(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	entries := make([]RecentEntry, len(rows))
	for i, r := range rows {
		entries[i] = RecentEntry{Name: r.Name, Result: r.Result}
	}
	return entries, nil
}

func (s *Store) SetResultRemoved(ctx context.Context, id uuid.UUID, at *time.Time) error {
	n, err := s.queries.SetResultRemoved(ctx, dbgen.SetResultRemovedParams{ID: id, RemovedAt: at})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
