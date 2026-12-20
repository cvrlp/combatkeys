package api

import (
	"errors"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func (s *server) GetProfile(w http.ResponseWriter, r *http.Request, name string) {
	profile, err := s.store.Profile(r.Context(), name)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, apigen.ErrorCodePlayerNotFound, "no account has this name")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, apigen.Profile{
		Name:           profile.Player.Nickname,
		CreatedAt:      *profile.Player.SignedUpAt,
		Bio:            profile.Details.Bio,
		Github:         profile.Details.GitHub,
		X:              profile.Details.X,
		Website:        profile.Details.Website,
		TestsCompleted: profile.TestsCompleted,
		SecondsTyping:  profile.SecondsTyping,
		Best:           toAPIResults(profile.Best),
		Recent:         toAPIRecent(profile.Recent),
		Places:         toAPIPlaces(profile.Places),
		Race:           toAPIRaceRecord(profile.Race),
	})
}

func toAPIRecent(r *store.RecentForm) *apigen.RecentForm {
	if r == nil {
		return nil
	}
	return &apigen.RecentForm{Tests: r.Tests, Wpm: r.WPM, Accuracy: r.Accuracy}
}
