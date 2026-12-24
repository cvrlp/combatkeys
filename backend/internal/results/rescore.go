package results

import (
	"context"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const rescoreBatch = 500

func (s *Service) Rescore(ctx context.Context) (int, error) {
	total := 0
	for {
		unchecked, err := s.store.UncheckedResults(ctx, rescoreBatch)
		if err != nil || len(unchecked) == 0 {
			return total, err
		}
		checks := make(map[uuid.UUID]store.Checks, len(unchecked))
		for _, r := range unchecked {
			checks[r.ID] = check(r.Events, r.DurationMs)
		}
		changed, err := s.store.SetChecks(ctx, checks)
		if err != nil {
			return total, err
		}
		total += changed
	}
}
