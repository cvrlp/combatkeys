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
}

func (s *Store) CreateAccount(ctx context.Context, guestID uuid.UUID, a NewAccount) (Player, error) {
	var p Player
	err := s.inTx(ctx, func(q *dbgen.Queries) error {
		var err error
		p, err = q.MakeAccount(ctx, dbgen.MakeAccountParams{ID: guestID, FirebaseUID: &a.FirebaseUID, Username: a.Username})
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
