package store_test

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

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

func detailsText(d store.Details) [4]string {
	var out [4]string
	for i, p := range []*string{d.Bio, d.GitHub, d.X, d.Website} {
		out[i] = "<null>"
		if p != nil {
			out[i] = *p
		}
	}
	return out
}

func TestSetDetails(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	ann := signedUp(t, s, "uid-ann", "Ann")
	guest := newPlayer(t, s)
	none := [4]string{"<null>", "<null>", "<null>", "<null>"}

	if got := detailsText(profile(t, s, "ann").Details); got != none {
		t.Errorf("a new account's details %q, want all null", got)
	}
	d := store.Details{Bio: new("Fast hands.\nRace me!"), GitHub: new("mighty-striker"), X: new("Mighty_Striker"), Website: new("https://mightystriker.dev")}
	if err := s.SetDetails(ctx, ann.ID, d); err != nil {
		t.Fatalf("SetDetails: %v", err)
	}
	if got, want := detailsText(profile(t, s, "ann").Details), detailsText(d); got != want {
		t.Errorf("details %q, want %q", got, want)
	}

	if err := s.SetDetails(ctx, ann.ID, store.Details{Bio: new(""), GitHub: d.GitHub, Website: d.Website}); err != nil {
		t.Fatalf("SetDetails clearing two: %v", err)
	}
	if got, want := detailsText(profile(t, s, "ann").Details), [4]string{"<null>", "mighty-striker", "<null>", "https://mightystriker.dev"}; got != want {
		t.Errorf("after clearing the bio with an empty string and X with nil: %q, want %q", got, want)
	}

	for _, id := range []uuid.UUID{guest.ID, uuid.New()} {
		if err := s.SetDetails(ctx, id, d); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("SetDetails(%s) = %v, want ErrNotFound for a guest or nobody", id, err)
		}
	}
}

func TestDetailsConstraints(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	account := signedUp(t, s, "uid-ann", "Ann").ID
	guest := newPlayer(t, s).ID
	const onlyAccounts, fit = "players_only_accounts_have_details", "players_details_fit"

	for _, c := range []struct {
		player     uuid.UUID
		set        string
		constraint string
	}{
		{guest, "bio = 'Hi'", onlyAccounts},
		{guest, "github = 'ann'", onlyAccounts},
		{guest, "x_username = 'ann'", onlyAccounts},
		{guest, "website = 'https://ann.example'", onlyAccounts},
		{account, "bio = ''", fit},
		{account, "github = ''", fit},
		{account, "x_username = ''", fit},
		{account, "website = ''", fit},
		{account, "bio = repeat('a', 251)", fit},
		{account, "github = repeat('a', 40)", fit},
		{account, "x_username = repeat('a', 16)", fit},
		{account, "website = repeat('a', 201)", fit},
	} {
		_, err := pool.Exec(t.Context(), "UPDATE players SET "+c.set+" WHERE id = $1", c.player)
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != c.constraint {
			t.Errorf("SET %s on %s: %v, want %s to refuse it", c.set, c.player, err, c.constraint)
		}
	}
	if _, err := pool.Exec(t.Context(), "UPDATE players SET bio = repeat('a', 250), github = repeat('a', 39), x_username = repeat('a', 15), website = repeat('a', 200) WHERE id = $1", account); err != nil {
		t.Errorf("an account with every detail at its longest: %v, want it kept", err)
	}
}

func TestRecentFormAveragesTheNewestTenTests(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	ann := signedUp(t, s, "uid-ann", "Ann")
	bob := signedUp(t, s, "uid-bob", "Bob")
	carl := signedUp(t, s, "uid-carl", "Carl")

	if got := profile(t, s, "ann").Recent; got != nil {
		t.Errorf("with no tests, recent form %+v, want nil", got)
	}

	oldest := saveResult(t, s, scored(newWordsResult(ann.ID, "time", 15), 500, 0.5, 15_000))
	if _, err := pool.Exec(ctx, "UPDATE results SET created_at = created_at - interval '1 hour' WHERE id = $1", oldest.ID); err != nil {
		t.Fatal(err)
	}
	for i := range 9 {
		saveResult(t, s, scored(newWordsResult(ann.ID, "words", 10), float64(61+i), 0.9, 5_000))
	}
	saveResult(t, s, scored(newResult(ann.ID, "passage"), 70, 0.9, 30_000))
	saveResult(t, s, scored(newWordsResult(bob.ID, "time", 15), 999, 1, 15_000))
	saveRace(t, s, newRace(finisher(ann.ID, 1, 45_999), finisher(carl.ID, 2, 50_000)))
	if _, err := pool.Exec(ctx, "UPDATE results SET created_at = now() + interval '1 hour' WHERE mode = 'race'"); err != nil {
		t.Fatal(err)
	}

	got := profile(t, s, "ann").Recent
	if got == nil || got.Tests != 10 || math.Abs(got.WPM-65.5) > 1e-9 || math.Abs(got.Accuracy-0.9) > 1e-9 {
		t.Errorf("recent form %+v, want 10 tests at 65.5 WPM and 0.9 accuracy: the newest ten typing tests, without the oldest, the newer race or Bob's test", got)
	}
	if got := profile(t, s, "carl").Recent; got != nil {
		t.Errorf("with only a race, recent form %+v, want nil", got)
	}
	if got := profile(t, s, "bob").Recent; got == nil || got.Tests != 1 || got.WPM != 999 || got.Accuracy != 1 {
		t.Errorf("with one test, recent form %+v, want 1 test at 999 WPM and accuracy 1", got)
	}
}
