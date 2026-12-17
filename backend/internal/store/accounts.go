package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const (
	KindGuest = "guest"
	KindUser  = "user"
)

var (
	ErrNameTaken     = errors.New("an account already has this name")
	ErrAccountExists = errors.New("this Firebase user already has an account")
)

const uniqueViolation = "23505"

type NewAccount struct {
	FirebaseUID string
	Username    string
	TokenHash   []byte
	ExpiresAt   time.Time
	SignedUpAt  time.Time
}

func (s *Store) CreateAccount(ctx context.Context, guestID uuid.UUID, a NewAccount) (Player, error) {
	var p Player
	err := s.inTx(ctx, func(q *dbgen.Queries) error {
		var err error
		p, err = q.MakeAccount(ctx, dbgen.MakeAccountParams{ID: guestID, FirebaseUID: &a.FirebaseUID, Username: a.Username, SignedUpAt: &a.SignedUpAt})
		if err != nil {
			return err
		}
		if err := q.DeletePlayerSessions(ctx, guestID); err != nil {
			return err
		}
		return q.CreateSession(ctx, dbgen.CreateSessionParams{TokenHash: a.TokenHash, PlayerID: guestID, ExpiresAt: a.ExpiresAt})
	})
	if err == nil {
		return p, nil
	}

	pgErr, unique := errors.AsType[*pgconn.PgError](err)
	unique = unique && pgErr.Code == uniqueViolation
	if !unique && !errors.Is(err, pgx.ErrNoRows) {
		return Player{}, err
	}
	exists, existsErr := s.queries.FirebaseUserHasAccount(ctx, &a.FirebaseUID)
	switch {
	case existsErr != nil:
		return Player{}, existsErr
	case exists, unique && pgErr.ConstraintName == "players_firebase_uid_key":
		return Player{}, ErrAccountExists
	case unique && pgErr.ConstraintName == "players_username_idx":
		return Player{}, ErrNameTaken
	case !unique:
		return Player{}, ErrNotFound
	}
	return Player{}, err
}

func (s *Store) NameTaken(ctx context.Context, name string) (bool, error) {
	return s.queries.NameTaken(ctx, name)
}

func (s *Store) AccountByFirebaseUID(ctx context.Context, uid string) (Player, error) {
	p, err := s.queries.AccountByFirebaseUID(ctx, &uid)
	return p, notFound(err)
}

func (s *Store) LastGuestResult(ctx context.Context, guestID uuid.UUID, since time.Time) (Result, error) {
	r, err := s.queries.LastTypingTest(ctx, dbgen.LastTypingTestParams{PlayerID: guestID, Since: since})
	return r, notFound(err)
}

func (s *Store) StartSession(ctx context.Context, playerID uuid.UUID, tokenHash []byte, expiresAt time.Time, guestResultID *uuid.UUID) error {
	return s.queries.CreateSession(ctx, dbgen.CreateSessionParams{
		TokenHash:     tokenHash,
		PlayerID:      playerID,
		ExpiresAt:     expiresAt,
		GuestResultID: guestResultID,
	})
}

func (s *Store) EndSession(ctx context.Context, tokenHash []byte) error {
	return s.queries.DeleteSession(ctx, tokenHash)
}

func (s *Store) EndAllSessions(ctx context.Context, playerID uuid.UUID) error {
	return s.queries.DeletePlayerSessions(ctx, playerID)
}

func (s *Store) SettleGuestResult(ctx context.Context, tokenHash []byte, keep bool) error {
	err := s.inTx(ctx, func(q *dbgen.Queries) error {
		offer, err := q.TakeGuestResult(ctx, tokenHash)
		if err != nil {
			return err
		}
		if keep {
			err := q.MoveResult(ctx, dbgen.MoveResultParams{PlayerID: offer.PlayerID, ID: *offer.GuestResultID})
			if err != nil {
				return err
			}
		}
		return q.ClearGuestResult(ctx, tokenHash)
	})
	return notFound(err)
}

func (s *Store) RenameAccount(ctx context.Context, id uuid.UUID, username string, now time.Time) (Player, error) {
	p, err := s.queries.RenameAccount(ctx, dbgen.RenameAccountParams{ID: id, Username: username, Now: &now})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation && pgErr.ConstraintName == "players_username_idx" {
		return Player{}, ErrNameTaken
	}
	return p, notFound(err)
}
