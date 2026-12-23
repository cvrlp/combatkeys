package api

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/google/uuid"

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
	previousBest, err := s.store.PreviousBest(r.Context(), res)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, toSavedResult(toAPIResult(res), previousBest))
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

	filter := store.ResultFilter{Length: params.Length, Limit: limit + 1}
	if params.Mode != nil {
		if !params.Mode.Valid() {
			writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "mode must be solo, race, time or words")
			return
		}
		filter.Mode = new(string(*params.Mode))
	}
	if params.Before != nil {
		before, ok := decodeCursor(*params.Before)
		if !ok {
			writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "before must be the next value of an earlier page")
			return
		}
		filter.Before = &before
	}

	results, err := s.store.ResultsByPlayer(r.Context(), p.ID, filter)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	var next *string
	if len(results) > limit {
		results = results[:limit]
		last := results[limit-1]
		next = new(encodeCursor(store.ResultCursor{CreatedAt: last.CreatedAt, ID: last.ID}))
	}
	writeJSON(w, http.StatusOK, apigen.ResultList{Results: toAPIResults(results), Next: next})
}

const cursorSize = 8 + 16

func encodeCursor(c store.ResultCursor) string {
	b := binary.BigEndian.AppendUint64(make([]byte, 0, cursorSize), uint64(c.CreatedAt.UnixMicro()))
	return base64.RawURLEncoding.EncodeToString(append(b, c.ID[:]...))
}

func decodeCursor(s string) (store.ResultCursor, bool) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(b) != cursorSize {
		return store.ResultCursor{}, false
	}
	micros := int64(binary.BigEndian.Uint64(b))
	at := time.UnixMicro(micros).UTC()
	if micros < 0 || at.Year() > 9999 {
		return store.ResultCursor{}, false
	}
	return store.ResultCursor{CreatedAt: at, ID: uuid.UUID(b[8:])}, true
}

func toEngineKeystrokes(events []apigen.Keystroke) []engine.Keystroke {
	out := make([]engine.Keystroke, len(events))
	for i, e := range events {
		out[i] = engine.Keystroke(e)
	}
	return out
}

func toAPIResults(results []store.Result) []apigen.Result {
	out := make([]apigen.Result, len(results))
	for i, r := range results {
		out[i] = toAPIResult(r)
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
		Consistency:  r.Consistency,
		DurationMs:   int64(r.DurationMs),
		VsGhosts:     r.VsGhosts,
		CreatedAt:    r.CreatedAt,
	}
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
