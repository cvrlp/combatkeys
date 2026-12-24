package api

import (
	"encoding/base64"
	"encoding/binary"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const (
	defaultResultsLimit = 20
	maxResultsLimit     = 100
)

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
