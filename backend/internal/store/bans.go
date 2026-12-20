package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const signedOutChannel = "player_signed_out"

func (s *Store) BanAccount(ctx context.Context, username string, now time.Time) (Player, error) {
	var p Player
	err := s.inTx(ctx, func(q *dbgen.Queries) error {
		var err error
		if p, err = q.BanAccount(ctx, dbgen.BanAccountParams{Name: username, Now: now}); err != nil {
			return err
		}
		if err := q.DeletePlayerSessions(ctx, p.ID); err != nil {
			return err
		}
		return q.Notify(ctx, dbgen.NotifyParams{Channel: signedOutChannel, Payload: p.ID.String()})
	})
	if err != nil {
		return Player{}, notFound(err)
	}
	return p, nil
}

func (s *Store) UnbanAccount(ctx context.Context, username string) (Player, error) {
	p, err := s.queries.UnbanAccount(ctx, username)
	return p, notFound(err)
}

func (s *Store) ListenSignOuts(ctx context.Context, signOut func(playerID uuid.UUID)) error {
	err := s.listenSignOuts(ctx, signOut)
	if ctx.Err() != nil {
		return nil
	}
	return fmt.Errorf("listen for sign-outs: %w", err)
}

func (s *Store) listenSignOuts(ctx context.Context, signOut func(playerID uuid.UUID)) error {
	conn, err := pgx.ConnectConfig(ctx, s.pool.Config().ConnConfig)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	if _, err := conn.Exec(ctx, "LISTEN "+signedOutChannel); err != nil {
		return err
	}
	for {
		notice, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		if id, err := uuid.Parse(notice.Payload); err == nil {
			signOut(id)
		}
	}
}
