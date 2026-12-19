package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/cheat"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const rescoreBatch = 500

func checks(events []engine.Keystroke, durationMs int64) (float64, cheat.Verdict) {
	return engine.Consistency(events, durationMs), cheat.Check(events)
}

func (s *Store) Rescore(ctx context.Context) (int, error) {
	total := 0
	for {
		rows, err := s.queries.UncheckedResults(ctx, rescoreBatch)
		if err != nil || len(rows) == 0 {
			return total, err
		}

		params := dbgen.SetChecksParams{
			Ids:           make([]uuid.UUID, len(rows)),
			Consistencies: make([]float64, len(rows)),
			Verdicts:      make([]string, len(rows)),
		}
		for i, row := range rows {
			events, err := decodeEvents(row.Events)
			if err != nil {
				return total, fmt.Errorf("read the keystrokes of result %s: %w", row.ID, err)
			}
			consistency, verdict := checks(events, int64(row.DurationMs))
			params.Ids[i], params.Consistencies[i], params.Verdicts[i] = row.ID, consistency, string(verdict)
		}

		changed, err := s.queries.SetChecks(ctx, params)
		if err != nil {
			return total, err
		}
		total += int(changed)
	}
}
