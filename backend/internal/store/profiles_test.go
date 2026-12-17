package store_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func scored(r store.NewResult, wpm, accuracy float64, durationMs int64) store.NewResult {
	r.Stats.WPM = wpm
	r.Stats.Accuracy = accuracy
	r.Stats.DurationMs = durationMs
	return r
}

func profile(t *testing.T, s *store.Store, name string) store.Profile {
	t.Helper()
	p, err := s.Profile(t.Context(), name)
	if err != nil {
		t.Fatalf("Profile(%q): %v", name, err)
	}
	return p
}

func TestProfileShowsTheBestOfEachLength(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	ann := signedUp(t, s, "uid-ann", "Ann")
	bob := signedUp(t, s, "uid-bob", "Bob")
	sixty := func(wpm, accuracy float64) store.Result {
		return saveResult(t, s, scored(newWordsResult(ann.ID, "time", 60), wpm, accuracy, 60_000))
	}

	sixty(80, 0.95)
	careful := sixty(80, 0.97)
	fast := sixty(85, 0.90)
	quick := saveResult(t, s, scored(newWordsResult(ann.ID, "time", 15), 90, 0.98, 15_000))
	words := saveResult(t, s, scored(newWordsResult(ann.ID, "words", 25), 70, 0.99, 21_400))
	saveResult(t, s, scored(newResult(ann.ID, "passage"), 75, 0.96, 30_500))
	saveRace(t, s, newRace(finisher(ann.ID, 1, 45_999)))
	saveResult(t, s, scored(newWordsResult(bob.ID, "time", 60), 150, 1, 60_000))
	saveResult(t, s, scored(newWordsResult(bob.ID, "words", 10), 150, 1, 4_000))

	got := profile(t, s, "ann")
	if got.Player.ID != ann.ID || got.Player.Nickname != "Ann" {
		t.Errorf("Profile(ann) found %+v, want Ann's account", got.Player)
	}
	if want := []uuid.UUID{quick.ID, fast.ID, words.ID}; !slices.Equal(resultIDs(got.Best), want) {
		t.Errorf("best %v, want %v: 15 s, then the 85 WPM over 60 s, then 25 words", resultIDs(got.Best), want)
	}
	if got.TestsCompleted != 6 {
		t.Errorf("tests completed %d, want 6: the time and words tests and the passage, not the race", got.TestsCompleted)
	}
	if got.SecondsTyping != 292 {
		t.Errorf("seconds typing %d, want 292: 292.899 s with the race, rounded down", got.SecondsTyping)
	}

	if _, err := pool.Exec(t.Context(), "DELETE FROM results WHERE id = $1", fast.ID); err != nil {
		t.Fatal(err)
	}
	got = profile(t, s, "ann")
	if want := []uuid.UUID{quick.ID, careful.ID, words.ID}; !slices.Equal(resultIDs(got.Best), want) {
		t.Errorf("without the 85: best %v, want %v: of two 80s, the more accurate one, though it came later", resultIDs(got.Best), want)
	}
	if got.TestsCompleted != 5 || got.SecondsTyping != 232 {
		t.Errorf("without the 85: %d tests and %d s, want 5 and 232", got.TestsCompleted, got.SecondsTyping)
	}
}

func TestProfileBreaksTiesByTheEarliest(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ann := signedUp(t, s, "uid-ann", "ann")
	first := saveResult(t, s, scored(newWordsResult(ann.ID, "time", 30), 100, 0.98, 30_000))
	second := saveResult(t, s, scored(newWordsResult(ann.ID, "time", 30), 100, 0.98, 30_000))
	if _, err := pool.Exec(t.Context(), "UPDATE results SET created_at = $2 WHERE id = $1", second.ID, first.CreatedAt.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}

	if got := resultIDs(profile(t, s, "ann").Best); !slices.Equal(got, []uuid.UUID{second.ID}) {
		t.Errorf("best %v, want only %v, the one made first", got, second.ID)
	}
}

func TestProfileFindsAccountsOnly(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	early := newPlayer(t, s)
	if _, err := s.UpdatePlayer(ctx, early.ID, store.PlayerUpdate{Nickname: new("Cat")}); err != nil {
		t.Fatal(err)
	}
	cat := signedUp(t, s, "uid-cat", "cat")
	guest := newPlayer(t, s)

	for _, name := range []string{"cat", "CAT", "Cat"} {
		got := profile(t, s, name)
		if got.Player.ID != cat.ID {
			t.Errorf("Profile(%q) found %s, want the account %s, not the guest also named Cat", name, got.Player.ID, cat.ID)
		}
		if len(got.Best) != 0 || got.TestsCompleted != 0 || got.SecondsTyping != 0 {
			t.Errorf("Profile(%q) of a new account = %+v, want no results and nothing best", name, got)
		}
	}
	for _, name := range []string{guest.Nickname, "nobody", "c_t", "c%", ""} {
		if _, err := s.Profile(ctx, name); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("Profile(%q) = %v, want ErrNotFound", name, err)
		}
	}
}
