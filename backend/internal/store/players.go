package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

type Player = dbgen.Player

type PlayerUpdate struct {
	Nickname               *string
	GhostConsent           *bool
	HiddenFromLeaderboards *bool
}

func (s *Store) CreateGuest(ctx context.Context, nickname string, tokenHash []byte, expiresAt time.Time) (Player, error) {
	var p Player
	err := s.inTx(ctx, func(q *dbgen.Queries) error {
		var err error
		if p, err = q.CreatePlayer(ctx, nickname); err != nil {
			return err
		}
		return q.CreateSession(ctx, dbgen.CreateSessionParams{
			TokenHash: tokenHash,
			PlayerID:  p.ID,
			ExpiresAt: expiresAt,
		})
	})
	if err != nil {
		return Player{}, err
	}
	return p, nil
}

func (s *Store) PlayerBySession(ctx context.Context, tokenHash []byte, now time.Time) (Player, error) {
	p, err := s.queries.PlayerBySession(ctx, dbgen.PlayerBySessionParams{TokenHash: tokenHash, Now: now})
	return p, notFound(err)
}

func (s *Store) UpdatePlayer(ctx context.Context, id uuid.UUID, u PlayerUpdate) (Player, error) {
	p, err := s.queries.UpdatePlayer(ctx, dbgen.UpdatePlayerParams{
		ID:                     id,
		Nickname:               u.Nickname,
		GhostConsent:           u.GhostConsent,
		HiddenFromLeaderboards: u.HiddenFromLeaderboards,
	})
	return p, notFound(err)
}

func (s *Store) DeletePlayer(ctx context.Context, id uuid.UUID) error {
	deleted, err := s.queries.DeletePlayer(ctx, id)
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}
