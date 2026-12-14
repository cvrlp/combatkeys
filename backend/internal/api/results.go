package api

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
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

	if (body.TextID == nil) == (body.WordTest == nil) {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "send either a textId or a wordTest")
		return
	}

	events := toEngineKeystrokes(body.Events)
	var scored store.NewResult
	if body.TextID != nil {
		scored, ok = s.scorePassage(w, r, *body.TextID, events)
	} else {
		scored, ok = scoreWordTest(w, *body.WordTest, events)
	}
	if !ok {
		return
	}
	if err := engine.CheckPlausible(scored.Stats); err != nil {
		writeError(w, http.StatusUnprocessableEntity, apigen.ErrorCodeImplausibleResult, err.Error())
		return
	}

	scored.PlayerID = p.ID
	scored.IdempotencyKey = params.IdempotencyKey
	scored.Events = events
	res, created, err := s.store.SaveResult(r.Context(), scored)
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

func (s *server) scorePassage(w http.ResponseWriter, r *http.Request, textID string, events []engine.Keystroke) (store.NewResult, bool) {
	text, err := s.store.TextByID(r.Context(), textID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, apigen.ErrorCodeTextNotFound, "no text with this id")
		return store.NewResult{}, false
	}
	if err != nil {
		s.internalError(w, r, err)
		return store.NewResult{}, false
	}

	state, err := engine.Replay(text.Body, events)
	if err != nil {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidEvents, err.Error())
		return store.NewResult{}, false
	}
	if !state.Finished {
		writeError(w, http.StatusUnprocessableEntity, apigen.ErrorCodeNotFinished, "the events don't finish the text")
		return store.NewResult{}, false
	}
	return store.NewResult{
		Mode:         string(apigen.ResultModeSolo),
		TextID:       &text.ID,
		RulesVersion: engine.RulesVersion,
		Stats:        engine.ComputeStats(state),
	}, true
}

func scoreWordTest(w http.ResponseWriter, ref apigen.WordTestRef, events []engine.Keystroke) (store.NewResult, bool) {
	test := content.WordTest{Mode: string(ref.Mode), Length: ref.Length, Seed: ref.Seed}
	words, err := test.Words()
	if err != nil {
		writeUnknownWordTest(w)
		return store.NewResult{}, false
	}

	state, err := engine.ReplayWords(words, test.LimitMs(), events)
	if err != nil {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidEvents, err.Error())
		return store.NewResult{}, false
	}
	if !state.Finished {
		writeError(w, http.StatusUnprocessableEntity, apigen.ErrorCodeNotFinished, "the events don't finish the words")
		return store.NewResult{}, false
	}
	if state.Abandoned {
		writeError(w, http.StatusUnprocessableEntity, apigen.ErrorCodeAbandoned, "the typing stopped before the time ran out")
		return store.NewResult{}, false
	}
	return store.NewResult{
		Mode:         test.Mode,
		TestLength:   &test.Length,
		Words:        words,
		RulesVersion: engine.WordsRulesVersion,
		Stats:        engine.ComputeWordsStats(state),
	}, true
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
	var length *int
	if r.TestLength != nil {
		length = new(int(*r.TestLength))
	}
	return apigen.Result{
		ID:           r.ID,
		TextID:       r.TextID,
		Mode:         apigen.ResultMode(r.Mode),
		Length:       length,
		RulesVersion: int(r.RulesVersion),
		Wpm:          r.Wpm,
		RawWpm:       r.RawWpm,
		Accuracy:     r.Accuracy,
		DurationMs:   int64(r.DurationMs),
		VsGhosts:     r.VsGhosts,
		CreatedAt:    r.CreatedAt,
	}
}
