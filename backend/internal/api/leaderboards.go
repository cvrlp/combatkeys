package api

import (
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const (
	leaderboardPageSize = 50
	maxLeaderboardPage  = 100
)

var manila = mustLoadLocation("Asia/Manila")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func startOfToday(now time.Time) time.Time {
	year, month, day := now.In(manila).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, manila)
}

func (s *server) GetLeaderboard(w http.ResponseWriter, r *http.Request, mode apigen.WordMode, length int, params apigen.GetLeaderboardParams) {
	if !content.KnownWordTest(string(mode), length) {
		writeUnknownWordTest(w)
		return
	}
	page := 1
	if params.Page != nil {
		page = *params.Page
	}
	if page < 1 || page > maxLeaderboardPage {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "page must be between 1 and 100")
		return
	}
	query := store.LeaderboardQuery{
		Mode:   string(mode),
		Length: length,
		Offset: (page - 1) * leaderboardPageSize,
		Limit:  leaderboardPageSize + 1,
	}
	if params.Period != nil {
		if !params.Period.Valid() {
			writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "period must be all or today")
			return
		}
		if *params.Period == apigen.LeaderboardPeriodToday {
			query.Since = new(startOfToday(s.cfg.Now()))
		}
	}

	entries, err := s.store.Leaderboard(r.Context(), query)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	hasMore := len(entries) > leaderboardPageSize
	if hasMore {
		entries = entries[:leaderboardPageSize]
	}
	writeJSON(w, http.StatusOK, apigen.Leaderboard{Entries: toAPIEntries(entries), HasMore: hasMore})
}

func toAPIEntries(entries []store.LeaderboardEntry) []apigen.LeaderboardEntry {
	out := make([]apigen.LeaderboardEntry, len(entries))
	for i, e := range entries {
		out[i] = apigen.LeaderboardEntry{
			Rank:        e.Rank,
			Name:        e.Name,
			Wpm:         e.Result.Wpm,
			Accuracy:    e.Result.Accuracy,
			RawWpm:      e.Result.RawWpm,
			Consistency: *e.Result.Consistency,
			CreatedAt:   e.Result.CreatedAt,
		}
	}
	return out
}

func toAPIPlaces(places []store.Place) []apigen.Place {
	out := make([]apigen.Place, len(places))
	for i, p := range places {
		out[i] = apigen.Place{Mode: apigen.WordMode(p.Mode), Length: p.Length, Rank: p.Rank}
	}
	return out
}
