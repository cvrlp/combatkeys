package api

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/results"
)

var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

var refusalAnswers = map[results.Reason]struct {
	status int
	code   apigen.ErrorCode
}{
	results.InvalidEvents: {http.StatusBadRequest, apigen.ErrorCodeInvalidEvents},
	results.NotFinished:   {http.StatusUnprocessableEntity, apigen.ErrorCodeNotFinished},
	results.Abandoned:     {http.StatusUnprocessableEntity, apigen.ErrorCodeAbandoned},
	results.Implausible:   {http.StatusUnprocessableEntity, apigen.ErrorCodeImplausibleResult},
}

func (s *server) SubmitResult(w http.ResponseWriter, r *http.Request, params apigen.SubmitResultParams) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	if !idempotencyKeyPattern.MatchString(params.IdempotencyKey) {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidIdempotencyKey, "the Idempotency-Key must be 1 to 64 letters, digits, underscores or hyphens")
		return
	}
	var body apigen.NewResult
	if !decodeJSON(w, r, &body) {
		return
	}
	if (body.TextID == nil) == (body.WordTest == nil) {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "send either a textId or a wordTest")
		return
	}

	submission := results.Submission{
		PlayerID:       p.ID,
		IdempotencyKey: params.IdempotencyKey,
		Events:         toEngineKeystrokes(body.Events),
	}
	var saved results.Saved
	var err error
	if body.TextID != nil {
		saved, err = s.results.SubmitPassage(r.Context(), submission, *body.TextID)
	} else {
		saved, err = s.results.SubmitWordTest(r.Context(), submission, toWordTest(*body.WordTest))
	}
	if err != nil {
		s.submitError(w, r, err)
		return
	}
	status := http.StatusOK
	if saved.New {
		status = http.StatusCreated
	}
	writeJSON(w, status, toSavedResult(toAPIResult(saved.Result), saved.PreviousBest))
}

func (s *server) submitError(w http.ResponseWriter, r *http.Request, err error) {
	if refusal, ok := errors.AsType[*results.Refusal](err); ok {
		answer := refusalAnswers[refusal.Reason]
		writeError(w, answer.status, answer.code, refusal.Error())
		return
	}
	switch {
	case errors.Is(err, results.ErrUnknownText):
		writeError(w, http.StatusNotFound, apigen.ErrorCodeTextNotFound, err.Error())
	case errors.Is(err, content.ErrUnknownTest):
		writeUnknownWordTest(w)
	default:
		s.internalError(w, r, err)
	}
}

func toWordTest(ref apigen.WordTestRef) content.WordTest {
	return content.WordTest{Mode: string(ref.Mode), Length: ref.Length, Seed: ref.Seed}
}

func toEngineKeystrokes(events []apigen.Keystroke) []engine.Keystroke {
	out := make([]engine.Keystroke, len(events))
	for i, e := range events {
		out[i] = engine.Keystroke(e)
	}
	return out
}

func toSavedResult(r apigen.Result, previousBest *float64) apigen.SavedResult {
	return apigen.SavedResult{
		ID:           r.ID,
		TextID:       r.TextID,
		Mode:         r.Mode,
		Length:       r.Length,
		RulesVersion: r.RulesVersion,
		Wpm:          r.Wpm,
		RawWpm:       r.RawWpm,
		Accuracy:     r.Accuracy,
		Consistency:  r.Consistency,
		DurationMs:   r.DurationMs,
		VsGhosts:     r.VsGhosts,
		CreatedAt:    r.CreatedAt,
		PreviousBest: previousBest,
	}
}
