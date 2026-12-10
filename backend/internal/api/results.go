package api

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const (
	defaultResultsLimit = 20
	maxResultsLimit     = 100
)

var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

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

	text, err := s.store.TextByID(r.Context(), body.TextID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, apigen.ErrorCodeTextNotFound, "no text with this id")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	events := toEngineKeystrokes(body.Events)
	state, err := engine.Replay(text.Body, events)
	if err != nil {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidEvents, err.Error())
		return
	}
	if !state.Finished {
		writeError(w, http.StatusUnprocessableEntity, apigen.ErrorCodeNotFinished, "the events don't finish the text")
		return
	}
	stats := engine.ComputeStats(state)
	if err := engine.CheckPlausible(stats); err != nil {
		writeError(w, http.StatusUnprocessableEntity, apigen.ErrorCodeImplausibleResult, err.Error())
		return
	}

	res, created, err := s.store.SaveResult(r.Context(), store.NewResult{
		PlayerID:       p.ID,
		TextID:         text.ID,
		Mode:           string(apigen.ResultModeSolo),
		IdempotencyKey: params.IdempotencyKey,
		RulesVersion:   engine.RulesVersion,
		Stats:          stats,
		Events:         events,
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, toAPIResult(res))
}

func (s *server) ListMyResults(w http.ResponseWriter, r *http.Request, params apigen.ListMyResultsParams) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	limit := defaultResultsLimit
	if params.Limit != nil {
		limit = *params.Limit
	}
	if limit < 1 || limit > maxResultsLimit {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "limit must be between 1 and 100")
		return
	}

	results, err := s.store.ResultsByPlayer(r.Context(), p.ID, int32(limit))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	list := apigen.ResultList{Results: make([]apigen.Result, len(results))}
	for i, res := range results {
		list.Results[i] = toAPIResult(res)
	}
	writeJSON(w, http.StatusOK, list)
}

func toEngineKeystrokes(events []apigen.Keystroke) []engine.Keystroke {
	out := make([]engine.Keystroke, len(events))
	for i, e := range events {
		out[i] = engine.Keystroke(e)
	}
	return out
}

func toAPIResult(r store.Result) apigen.Result {
	return apigen.Result{
		ID:           r.ID,
		TextID:       r.TextID,
		Mode:         apigen.ResultMode(r.Mode),
		RulesVersion: int(r.RulesVersion),
		Wpm:          r.Wpm,
		RawWpm:       r.RawWpm,
		Accuracy:     r.Accuracy,
		DurationMs:   int64(r.DurationMs),
		VsGhosts:     r.VsGhosts,
		CreatedAt:    r.CreatedAt,
	}
}
