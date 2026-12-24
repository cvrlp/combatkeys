package results_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func saveUnchecked(t *testing.T, st *store.Store, gaps []int64, durationMs int64) store.Result {
	t.Helper()
	res, _, err := st.SaveResult(t.Context(), store.NewResult{
		PlayerID:       newGuest(t, st).ID,
		Mode:           "time",
		TestLength:     new(60),
		Words:          []string{"that", "river", "small"},
		IdempotencyKey: uuid.NewString(),
		RulesVersion:   engine.WordsRulesVersion,
		Stats:          engine.Stats{DurationMs: durationMs, WPM: 80, RawWPM: 80, Accuracy: 1, Progress: 1},
		Events:         keysWithGaps(gaps),
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func rescore(t *testing.T, svc *results.Service, want int) {
	t.Helper()
	if n, err := svc.Rescore(t.Context()); err != nil || n != want {
		t.Fatalf("Rescore = %d, %v; want %d", n, err, want)
	}
}

func TestRescoreChecksTheKeystrokes(t *testing.T) {
	t.Parallel()
	svc, st, _ := setUp(t)
	cases := []struct {
		name        string
		gaps        []int64
		durationMs  int64
		consistency float64
		verdict     string
	}{
		{"a person", personGaps, 4400, 96.30, "passed"},
		{"a person who stopped before the time ran out", personGaps, 5000, 74.72, "passed"},
		{"a script with a fixed delay", evenGaps, 5900, 100, "too_even"},
		{"a script in one burst", burstGaps, 2000, 0, "too_fast"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := saveUnchecked(t, st, c.gaps, c.durationMs)
			rescore(t, svc, 1)
			wantChecks(t, onlyResult(t, st, res.PlayerID), c.consistency, c.verdict)
		})
	}
}

func TestRescoreFillsOnlyMissingChecks(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	person, checked, noKeystrokes := saveUnchecked(t, st, personGaps, 4400), saveUnchecked(t, st, evenGaps, 5900), saveUnchecked(t, st, personGaps, 4400)
	racer := newGuest(t, st)
	saveRace(t, svc, privateRace(finisher(racer, 1, personGaps, 4400)))

	exec(t, pool, "UPDATE results SET consistency = NULL, cheat_check = NULL")
	exec(t, pool, "UPDATE results SET consistency = 12, cheat_check = 'passed' WHERE id = $1", checked.ID)
	exec(t, pool, "DELETE FROM keystrokes WHERE result_id = $1", noKeystrokes.ID)

	rescore(t, svc, 2)
	wantChecks(t, onlyResult(t, st, person.PlayerID), 96.30, "passed")
	wantChecks(t, onlyResult(t, st, racer.ID), 96.30, "passed")
	wantChecks(t, onlyResult(t, st, checked.PlayerID), 12, "passed")
	if res := onlyResult(t, st, noKeystrokes.PlayerID); res.Consistency != nil || res.CheatCheck != nil {
		t.Errorf("without keystrokes: consistency %v, cheat check %v; want neither", show(res.Consistency), show(res.CheatCheck))
	}

	rescore(t, svc, 0)
}

func TestRescoreHandlesMoreThanOneBatch(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	saveUnchecked(t, st, personGaps, 4400)
	exec(t, pool, `
		WITH copies AS (
			INSERT INTO results (player_id, mode, test_length, rules_version, wpm, raw_wpm, accuracy, duration_ms)
			SELECT player_id, mode, test_length, rules_version, wpm, raw_wpm, accuracy, duration_ms
			FROM results, generate_series(1, 1000)
			RETURNING id
		)
		INSERT INTO keystrokes (result_id, events, event_count)
		SELECT copies.id, events, event_count FROM copies, keystrokes`)

	rescore(t, svc, 1001)
	rescore(t, svc, 0)
}

func TestRescoreNamesAResultItCannotRead(t *testing.T) {
	t.Parallel()
	svc, st, pool := setUp(t)
	res := saveUnchecked(t, st, personGaps, 4400)
	exec(t, pool, "UPDATE keystrokes SET events = 'damaged'")

	if n, err := svc.Rescore(t.Context()); err == nil || !strings.Contains(err.Error(), res.ID.String()) || n != 0 {
		t.Errorf("Rescore = %d, %v; want 0 and an error naming %s", n, err, res.ID)
	}
}
