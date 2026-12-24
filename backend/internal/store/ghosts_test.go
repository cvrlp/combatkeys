package store_test

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func typed(body string, wpm float64, firstKeyMs int64) []engine.Keystroke {
	keys := make([]engine.Keystroke, len(body))
	for i := range keys {
		keys[i] = engine.Keystroke{Key: body[i : i+1], T: firstKeyMs + int64(float64(i)*12_000/wpm)}
	}
	return keys
}

func answer(t *testing.T, s *store.Store, p store.Player, consent bool) {
	t.Helper()
	if _, err := s.UpdatePlayer(t.Context(), p.ID, store.PlayerUpdate{GhostConsent: &consent}); err != nil {
		t.Fatal(err)
	}
}

func newGhostPlayer(t *testing.T, s *store.Store) store.Player {
	t.Helper()
	p := newPlayer(t, s)
	answer(t, s, p, true)
	return p
}

func record(t *testing.T, s *store.Store, p store.Player, text content.Text, wpm float64) store.Result {
	t.Helper()
	return recordWithRules(t, s, p, text, wpm, engine.RulesVersion)
}

func recordWithRules(t *testing.T, s *store.Store, p store.Player, text content.Text, wpm float64, rules int) store.Result {
	t.Helper()
	return saveResult(t, s, store.NewResult{
		PlayerID:       p.ID,
		TextID:         &text.ID,
		Mode:           "solo",
		IdempotencyKey: uuid.NewString(),
		RulesVersion:   rules,
		Stats:          engine.Stats{DurationMs: 10_000, WPM: wpm, RawWPM: wpm, Accuracy: 1, Progress: 1},
		Events:         typed(text.Body, wpm, 0),
		Checks:         passed(),
	})
}

func pick(t *testing.T, s *store.Store, q store.RecordingQuery) (store.Text, []uuid.UUID) {
	t.Helper()
	text, recordings, err := s.PickRecordings(t.Context(), q)
	if err != nil {
		t.Fatalf("PickRecordings: %v", err)
	}
	ids := make([]uuid.UUID, len(recordings))
	for i, r := range recordings {
		ids[i] = r.ResultID
	}
	return text, ids
}

func sameIDs(got []uuid.UUID, want ...uuid.UUID) bool {
	got, want = slices.Clone(got), slices.Clone(want)
	slices.SortFunc(got, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	slices.SortFunc(want, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	return slices.Equal(got, want)
}

func TestOnlyPlayersWhoAgreedBecomeGhosts(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	agreed, refused, unasked := newGhostPlayer(t, s), newPlayer(t, s), newPlayer(t, s)
	answer(t, s, refused, false)
	theirs := record(t, s, agreed, textA, 60)
	record(t, s, refused, textA, 60)
	record(t, s, unasked, textA, 60)

	query := store.RecordingQuery{TargetWPM: 60, Count: 3}
	if _, got := pick(t, s, query); !sameIDs(got, theirs.ID) {
		t.Errorf("picked %v, want only %v from the player who agreed", got, theirs.ID)
	}

	answer(t, s, agreed, false)
	if _, got := pick(t, s, query); len(got) != 0 {
		t.Errorf("picked %v after its player changed their answer to no", got)
	}
}

func TestWordTestsNeverBecomeGhosts(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newGhostPlayer(t, s)
	passage := record(t, s, p, textA, 60)
	saveResult(t, s, newWordsResult(p.ID, "time", 60))
	saveResult(t, s, newWordsResult(p.ID, "words", 25))

	var only uuid.UUID
	if err := pool.QueryRow(t.Context(), "SELECT id FROM ghost_pool").Scan(&only); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, "ghost_pool"); n != 1 || only != passage.ID {
		t.Errorf("%d possible ghosts, the first one %s; want only the passage %s", n, only, passage.ID)
	}
}

func TestPrivateRacesNeverBecomeGhosts(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	p := newGhostPlayer(t, s)
	events := typed(textA.Body, 60, 412)
	var public store.NewRace
	for _, kind := range []string{"private", "public"} {
		race := newRace(finisher(p.ID, 1, 30_000))
		race.Kind = kind
		race.Participants[0].Events = events
		saveRace(t, s, race)
		public = race
	}

	_, recordings, err := s.PickRecordings(t.Context(), store.RecordingQuery{TargetWPM: 60, Count: 3})
	if err != nil || len(recordings) != 1 {
		t.Fatalf("picked %v, %v; want one recording", recordings, err)
	}
	results, err := s.ResultsByPlayer(t.Context(), p.ID, store.ResultFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(results, func(r store.Result) bool { return *r.RaceID == public.ID })
	if got := recordings[0]; got.ResultID != results[i].ID || got.Mode != "race" || !slices.Equal(got.Events, events) {
		t.Errorf("picked %+v, want the public race's result %s with its keystrokes", got, results[i].ID)
	}
}

func TestRecordingsMatchTheSpeed(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA, textB)
	p := newGhostPlayer(t, s)
	var near []uuid.UUID
	for _, wpm := range []float64{56, 60, 64} {
		near = append(near, record(t, s, p, textA, wpm).ID)
	}
	record(t, s, p, textA, 130)
	for _, wpm := range []float64{20, 100, 140, 150, 160} {
		record(t, s, p, textB, wpm)
	}

	for range 20 {
		text, got := pick(t, s, store.RecordingQuery{TargetWPM: 60, Count: 3})
		if text.ID != textA.ID || !sameIDs(got, near...) {
			t.Fatalf("picked %v on %s, want the three near 60 WPM on %s", got, text.ID, textA.ID)
		}
	}
}

func TestDistantSpeedsAreBetterThanNoGhosts(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA, textB)
	p := newGhostPlayer(t, s)
	record(t, s, p, textB, 50)
	var all []uuid.UUID
	for _, wpm := range []float64{110, 150, 190} {
		all = append(all, record(t, s, p, textA, wpm).ID)
	}

	if text, got := pick(t, s, store.RecordingQuery{TargetWPM: 50, Count: 3}); text.ID != textA.ID || !sameIDs(got, all...) {
		t.Errorf("picked %v on %s, want all three on %s", got, text.ID, textA.ID)
	}
}

func TestSimilarRecordingsTakeTurns(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA, textB)
	p := newGhostPlayer(t, s)
	for _, text := range []content.Text{textA, textB} {
		for _, wpm := range []float64{58, 60, 62} {
			record(t, s, p, text, wpm)
		}
	}

	seen := make(map[uuid.UUID]bool)
	for range 100 {
		_, got := pick(t, s, store.RecordingQuery{TargetWPM: 60, Count: 1})
		for _, id := range got {
			seen[id] = true
		}
	}
	if len(seen) != 6 {
		t.Errorf("100 picks used %d of the 6 equally good recordings, want all of them", len(seen))
	}
}

func TestTooFewRecordingsStillGivesAText(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA, textB)
	query := store.RecordingQuery{TargetWPM: 60, Count: 3, ExcludeText: textB.ID}
	for range 20 {
		if text, got := pick(t, s, query); text.ID != textA.ID || len(got) != 0 {
			t.Fatalf("with an empty pool: %v on %q, want no recordings on %s", got, text.ID, textA.ID)
		}
	}

	only := record(t, s, newGhostPlayer(t, s), textA, 60)
	if text, got := pick(t, s, query); text.ID != textA.ID || !sameIDs(got, only.ID) {
		t.Errorf("with one recording: %v on %q, want %v on %s", got, text.ID, only.ID, textA.ID)
	}
}

func TestRecordingsThatCannotBeGhosts(t *testing.T) {
	t.Parallel()
	slow := typed(textA.Body, 60, 0)
	extra := 5_001 - (slow[4].T - slow[3].T)
	for i := 4; i < len(slow); i++ {
		slow[i].T += extra
	}
	cases := map[string]func(t *testing.T, s *store.Store, p store.Player, q *store.RecordingQuery){
		"the text just raced": func(t *testing.T, s *store.Store, p store.Player, q *store.RecordingQuery) {
			record(t, s, p, textA, 60)
			q.ExcludeText = textA.ID
		},
		"a retired text": func(t *testing.T, s *store.Store, p store.Player, _ *store.RecordingQuery) {
			record(t, s, p, textA, 60)
			syncTexts(t, s, textB)
		},
		"a text that has changed": func(t *testing.T, s *store.Store, p store.Player, _ *store.RecordingQuery) {
			record(t, s, p, textA, 60)
			changed := textA
			changed.Body = "Now " + changed.Body
			syncTexts(t, s, changed, textB)
		},
		"a text that is shorter now": func(t *testing.T, s *store.Store, p store.Player, _ *store.RecordingQuery) {
			record(t, s, p, textA, 60)
			shorter := textA
			shorter.Body = strings.TrimSuffix(shorter.Body, " fox")
			syncTexts(t, s, shorter, textB)
		},
		"a pause over 5 seconds": func(t *testing.T, s *store.Store, p store.Player, _ *store.RecordingQuery) {
			paused := newResult(p.ID, "paused")
			paused.Events = slow
			saveResult(t, s, paused)
		},
	}
	for name, setUp := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, _ := newStore(t)
			syncTexts(t, s, textA, textB)
			query := store.RecordingQuery{TargetWPM: 60, Count: 3}
			setUp(t, s, newGhostPlayer(t, s), &query)

			if text, got := pick(t, s, query); len(got) != 0 || text.ID == "" {
				t.Errorf("picked %v on %q, want a text and no recordings", got, text.ID)
			}
		})
	}
}

func TestRoommatesAndOldRulesAreLeftOut(t *testing.T) {
	t.Parallel()
	for name, rules := range map[string]int{"a roommate": engine.RulesVersion, "older typing rules": engine.RulesVersion - 1} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, _ := newStore(t)
			syncTexts(t, s, textA, textB)
			unwanted := newGhostPlayer(t, s)
			query := store.RecordingQuery{TargetWPM: 60, Count: 5}
			if rules == engine.RulesVersion {
				query.ExcludePlayers = []uuid.UUID{uuid.New(), unwanted.ID}
			}
			wanted := record(t, s, newGhostPlayer(t, s), textA, 60)
			for _, wpm := range []float64{55, 65} {
				recordWithRules(t, s, unwanted, textA, wpm, rules)
			}
			for _, wpm := range []float64{54, 56, 58, 62, 64, 66} {
				recordWithRules(t, s, unwanted, textB, wpm, rules)
			}

			if text, got := pick(t, s, query); text.ID != textA.ID || !sameIDs(got, wanted.ID) {
				t.Errorf("picked %v on %s, want only %v on %s", got, text.ID, wanted.ID, textA.ID)
			}
		})
	}
}

func TestATargetOfZeroStillPicks(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	only := record(t, s, newGhostPlayer(t, s), textA, 60)

	if _, got := pick(t, s, store.RecordingQuery{Count: 3}); !sameIDs(got, only.ID) {
		t.Errorf("picked %v, want %v", got, only.ID)
	}
}

func TestAnUnusableRecordingIsReplaced(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	p := newGhostPlayer(t, s)
	for i := range 3 {
		unfinished := newResult(p.ID, "unfinished-"+strconv.Itoa(i))
		unfinished.Stats.WPM = 60
		saveResult(t, s, unfinished)
	}
	good := record(t, s, p, textA, 75)

	if _, got := pick(t, s, store.RecordingQuery{TargetWPM: 60, Count: 1}); !sameIDs(got, good.ID) {
		t.Errorf("picked %v, want %v: the others don't finish the text", got, good.ID)
	}
}

func TestAverageWPM(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	regular, newcomer, stranger := newPlayer(t, s), newPlayer(t, s), newPlayer(t, s)
	for _, wpm := range []float64{300, 300, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50} {
		record(t, s, regular, textA, wpm)
	}
	record(t, s, stranger, textA, 99)

	average := func() float64 {
		t.Helper()
		got, err := s.AverageWPM(t.Context(), []uuid.UUID{regular.ID, newcomer.ID})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Errorf("averages %v, want only the one for %s", got, regular.ID)
		}
		return got[regular.ID]
	}
	if got := average(); math.Abs(got-45.5) > 1e-9 {
		t.Errorf("average %v, want 45.5: the last 10 of 12 results", got)
	}

	timed := newWordsResult(regular.ID, "time", 60)
	timed.Stats.WPM = 141
	saveResult(t, s, timed)
	if got := average(); math.Abs(got-55.5) > 1e-9 {
		t.Errorf("average %v after a time test at 141 WPM, want 55.5: it counts and pushes out the oldest", got)
	}
}
