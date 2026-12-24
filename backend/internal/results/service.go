package results

import (
	"github.com/cvrlp/combatkeys/backend/internal/cheat"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

type Service struct {
	store *store.Store
}

func New(st *store.Store) *Service {
	return &Service{store: st}
}

func check(events []engine.Keystroke, durationMs int64) store.Checks {
	return store.Checks{
		Consistency: engine.Consistency(events, durationMs),
		Verdict:     string(cheat.Check(events)),
	}
}
