package results

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const modePassage = "solo"

var ErrUnknownText = errors.New("no text with this id")

type Reason int

const (
	InvalidEvents Reason = iota + 1
	NotFinished
	Abandoned
	Implausible
)

type Refusal struct {
	Reason  Reason
	message string
}

func (r *Refusal) Error() string {
	return r.message
}

func refuse(reason Reason, message string) error {
	return &Refusal{Reason: reason, message: message}
}

type Submission struct {
	PlayerID       uuid.UUID
	IdempotencyKey string
	Events         []engine.Keystroke
}

type Saved struct {
	Result       store.Result
	New          bool
	PreviousBest *float64
}

func (s *Service) SubmitPassage(ctx context.Context, sub Submission, textID string) (Saved, error) {
	text, err := s.store.TextByID(ctx, textID)
	if errors.Is(err, store.ErrNotFound) {
		return Saved{}, ErrUnknownText
	}
	if err != nil {
		return Saved{}, err
	}

	state, err := engine.Replay(text.Body, sub.Events)
	if err != nil {
		return Saved{}, refuse(InvalidEvents, err.Error())
	}
	if !state.Finished {
		return Saved{}, refuse(NotFinished, "the events don't finish the text")
	}
	return s.save(ctx, sub, store.NewResult{
		Mode:         modePassage,
		TextID:       &text.ID,
		RulesVersion: engine.RulesVersion,
		Stats:        engine.ComputeStats(state),
	})
}

func (s *Service) SubmitWordTest(ctx context.Context, sub Submission, test content.WordTest) (Saved, error) {
	words, err := test.Words()
	if err != nil {
		return Saved{}, err
	}

	state, err := engine.ReplayWords(words, test.LimitMs(), sub.Events)
	if err != nil {
		return Saved{}, refuse(InvalidEvents, err.Error())
	}
	if !state.Finished {
		return Saved{}, refuse(NotFinished, "the events don't finish the words")
	}
	if state.Abandoned {
		return Saved{}, refuse(Abandoned, "the typing stopped before the time ran out")
	}
	return s.save(ctx, sub, store.NewResult{
		Mode:         test.Mode,
		TestLength:   &test.Length,
		Words:        words,
		RulesVersion: engine.WordsRulesVersion,
		Stats:        engine.ComputeWordsStats(state),
	})
}

func (s *Service) save(ctx context.Context, sub Submission, r store.NewResult) (Saved, error) {
	if err := engine.CheckPlausible(r.Stats); err != nil {
		return Saved{}, refuse(Implausible, err.Error())
	}

	r.PlayerID = sub.PlayerID
	r.IdempotencyKey = sub.IdempotencyKey
	r.Events = sub.Events
	r.Checks = new(check(sub.Events, r.Stats.DurationMs))
	res, created, err := s.store.SaveResult(ctx, r)
	if err != nil {
		return Saved{}, err
	}
	previousBest, err := s.store.PreviousBest(ctx, res)
	if err != nil {
		return Saved{}, err
	}
	return Saved{Result: res, New: created, PreviousBest: previousBest}, nil
}
