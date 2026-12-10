package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

type Result = dbgen.Result

type NewResult struct {
	PlayerID       uuid.UUID
	TextID         string
	Mode           string
	IdempotencyKey string
	RulesVersion   int
	Stats          engine.Stats
	Events         []engine.Keystroke
}

func (s *Store) SaveResult(ctx context.Context, r NewResult) (Result, bool, error) {
	events, err := encodeEvents(r.Events)
	if err != nil {
		return Result{}, false, err
	}

	var res Result
	created := false
	err = s.inTx(ctx, func(q *dbgen.Queries) error {
		var err error
		res, err = q.CreateResult(ctx, dbgen.CreateResultParams{
			PlayerID:       r.PlayerID,
			TextID:         r.TextID,
			Mode:           r.Mode,
			RulesVersion:   int32(r.RulesVersion),
			Wpm:            r.Stats.WPM,
			RawWpm:         r.Stats.RawWPM,
			Accuracy:       r.Stats.Accuracy,
			DurationMs:     int32(r.Stats.DurationMs),
			IdempotencyKey: &r.IdempotencyKey,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			res, err = q.ResultByIdempotencyKey(ctx, dbgen.ResultByIdempotencyKeyParams{
				PlayerID:       r.PlayerID,
				IdempotencyKey: &r.IdempotencyKey,
			})
			return err
		}
		if err != nil {
			return err
		}
		created = true
		err = q.CreateKeystrokes(ctx, dbgen.CreateKeystrokesParams{
			ResultID:   res.ID,
			Events:     events,
			EventCount: int32(len(r.Events)),
		})
		if err != nil {
			return err
		}
		return q.CreateAnticheatJob(ctx, res.ID)
	})
	if err != nil {
		return Result{}, false, err
	}
	return res, created, nil
}

func (s *Store) ResultsByPlayer(ctx context.Context, playerID uuid.UUID, limit int32) ([]Result, error) {
	return s.queries.ResultsByPlayer(ctx, dbgen.ResultsByPlayerParams{PlayerID: playerID, Limit: limit})
}
