package api

import (
	"net/http"
	"time"
	_ "time/tzdata"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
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
	offset, ok := leaderboardOffset(w, params.Page)
	if !ok {
		return
	}
	query := store.LeaderboardQuery{
		Mode:   string(mode),
		Length: length,
		Offset: offset,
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
	entries, hasMore := firstPage(entries)
	writeJSON(w, http.StatusOK, apigen.Leaderboard{Entries: toAPIEntries(entries), HasMore: hasMore})
}

func (s *server) GetRaceLeaderboard(w http.ResponseWriter, r *http.Request, params apigen.GetRaceLeaderboardParams) {
	offset, ok := leaderboardOffset(w, params.Page)
	if !ok {
		return
	}
	entries, err := s.store.RaceLeaderboard(r.Context(), offset, leaderboardPageSize+1)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	entries, hasMore := firstPage(entries)
	writeJSON(w, http.StatusOK, apigen.RaceLeaderboard{Entries: toAPIRaceEntries(entries), HasMore: hasMore})
}

func leaderboardOffset(w http.ResponseWriter, page *int) (offset int, ok bool) {
	if page == nil {
		return 0, true
	}
	if *page < 1 || *page > maxLeaderboardPage {
		writeError(w, http.StatusBadRequest, apigen.ErrorCodeInvalidRequest, "page must be between 1 and 100")
		return 0, false
	}
	return (*page - 1) * leaderboardPageSize, true
}

func firstPage[T any](entries []T) (page []T, hasMore bool) {
	if len(entries) > leaderboardPageSize {
		return entries[:leaderboardPageSize], true
	}
	return entries, false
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

func toAPIRaceEntries(entries []store.RaceEntry) []apigen.RaceLeaderboardEntry {
	out := make([]apigen.RaceLeaderboardEntry, len(entries))
	for i, e := range entries {
		out[i] = apigen.RaceLeaderboardEntry{
			Rank:       e.Rank,
			Name:       e.Name,
			Title:      apigen.RaceTitle(rating.TitleOf(e.Rating)),
			Rating:     rating.Shown(e.Rating),
			Races:      e.Races,
			Wins:       e.Wins,
			AverageWpm: e.AverageWPM,
		}
	}
	return out
}

func toAPIRaceRecord(r store.RaceRecord) apigen.RaceRecord {
	record := apigen.RaceRecord{Races: r.Races, Wins: r.Wins}
	if r.Races >= rating.PlacementRaces {
		record.Rating = new(rating.Shown(r.Rating))
		record.Title = new(apigen.RaceTitle(rating.TitleOf(r.Rating)))
		record.Next = toAPINextTitle(r.Rating)
		record.Rank = r.Rank
	}
	return record
}

func toAPINextTitle(current float64) *apigen.NextRaceTitle {
	next, ok := rating.NextTitle(current)
	if !ok {
		return nil
	}
	return &apigen.NextRaceTitle{Title: apigen.RaceTitle(next.Title), From: next.From, Rating: next.Rating}
}
