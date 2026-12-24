package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

type Checks struct {
	Consistency float64
	Verdict     string
}

func (c *Checks) columns() (consistency *float64, verdict *string) {
	if c == nil {
		return nil, nil
	}
	return &c.Consistency, &c.Verdict
}

type UncheckedResult struct {
	ID         uuid.UUID
	DurationMs int64
	Events     []engine.Keystroke
}

func (s *Store) UncheckedResults(ctx context.Context, limit int) ([]UncheckedResult, error) {
	rows, err := s.queries.UncheckedResults(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	unchecked := make([]UncheckedResult, len(rows))
	for i, row := range rows {
		events, err := decodeEvents(row.Events)
		if err != nil {
			return nil, fmt.Errorf("read the keystrokes of result %s: %w", row.ID, err)
		}
		unchecked[i] = UncheckedResult{ID: row.ID, DurationMs: int64(row.DurationMs), Events: events}
	}
	return unchecked, nil
}

func (s *Store) SetChecks(ctx context.Context, checks map[uuid.UUID]Checks) (int, error) {
	var params dbgen.SetChecksParams
	for id, c := range checks {
		params.Ids = append(params.Ids, id)
		params.Consistencies = append(params.Consistencies, c.Consistency)
		params.Verdicts = append(params.Verdicts, c.Verdict)
	}
	changed, err := s.queries.SetChecks(ctx, params)
	return int(changed), err
}
