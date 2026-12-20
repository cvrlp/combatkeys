package store_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var (
	personGaps = []int64{45, 80, 60, 120, 55, 95, 70}
	evenGaps   = []int64{100}
	burstGaps  = []int64{5}
)

func keysWithGaps(gaps []int64) []engine.Keystroke {
	keys := []engine.Keystroke{{Key: "a", T: 0}}
	for i := range 59 {
		keys = append(keys, engine.Keystroke{Key: "a", T: keys[i].T + gaps[i%len(gaps)]})
	}
	return keys
}

func wantChecks(t *testing.T, res store.Result, consistency float64, verdict string) {
	t.Helper()
	if res.Consistency == nil || math.Abs(*res.Consistency-consistency) > 0.01 {
		t.Errorf("consistency %v, want %.2f", show(res.Consistency), consistency)
	}
	if res.CheatCheck == nil || *res.CheatCheck != verdict {
		t.Errorf("cheat check %v, want %s", show(res.CheatCheck), verdict)
	}
}

func show[T any](v *T) any {
	if v == nil {
		return "none"
	}
	return *v
}

func onlyResult(t *testing.T, s *store.Store, playerID uuid.UUID) store.Result {
	t.Helper()
	results, err := s.ResultsByPlayer(t.Context(), playerID, store.ResultFilter{Limit: 2})
	if err != nil || len(results) != 1 {
		t.Fatalf("results %v, %v; want exactly one", results, err)
	}
	return results[0]
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func rescore(t *testing.T, s *store.Store, want int) {
	t.Helper()
	if n, err := s.Rescore(t.Context()); err != nil || n != want {
		t.Fatalf("Rescore = %d, %v; want %d", n, err, want)
	}
}

func TestSaveResultStoresConsistencyAndVerdict(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)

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
			p := newPlayer(t, s)
			r := newWordsResult(p.ID, "time", 60)
			r.Events = keysWithGaps(c.gaps)
			r.Stats.DurationMs = c.durationMs

			wantChecks(t, saveResult(t, s, r), c.consistency, c.verdict)
			wantChecks(t, onlyResult(t, s, p.ID), c.consistency, c.verdict)
		})
	}
}

func TestSaveRaceStoresConsistencyAndVerdict(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	person, script := newPlayer(t, s), newPlayer(t, s)
	first, second := finisher(person.ID, 1, 4400), finisher(script.ID, 2, 5900)
	first.Events, second.Events = keysWithGaps(personGaps), keysWithGaps(evenGaps)
	saveRace(t, s, newRace(first, second))

	wantChecks(t, onlyResult(t, s, person.ID), 96.30, "passed")
	wantChecks(t, onlyResult(t, s, script.ID), 100, "too_even")
}

func TestDatabaseRefusesUnknownVerdicts(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	saveResult(t, s, newWordsResult(newPlayer(t, s).ID, "time", 60))

	_, err := pool.Exec(t.Context(), "UPDATE results SET cheat_check = 'maybe'")
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != "results_cheat_check_check" {
		t.Errorf("err = %v, want it refused by results_cheat_check_check", err)
	}
}

func TestRescoreFillsOnlyMissingChecks(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	save := func(gaps []int64, durationMs int64) store.Player {
		p := newPlayer(t, s)
		r := newWordsResult(p.ID, "time", 60)
		r.Events = keysWithGaps(gaps)
		r.Stats.DurationMs = durationMs
		saveResult(t, s, r)
		return p
	}
	person, script := save(personGaps, 4400), save(evenGaps, 5900)
	checked, noKeystrokes := save(evenGaps, 5900), save(personGaps, 4400)
	racer := newPlayer(t, s)
	raced := finisher(racer.ID, 1, 4400)
	raced.Events = keysWithGaps(personGaps)
	saveRace(t, s, newRace(raced))

	exec(t, pool, "UPDATE results SET consistency = NULL, cheat_check = NULL WHERE player_id <> $1", checked.ID)
	exec(t, pool, "UPDATE results SET consistency = 12, cheat_check = 'passed' WHERE player_id = $1", checked.ID)
	exec(t, pool, "DELETE FROM keystrokes USING results WHERE results.id = keystrokes.result_id AND player_id = $1", noKeystrokes.ID)

	rescore(t, s, 3)
	wantChecks(t, onlyResult(t, s, person.ID), 96.30, "passed")
	wantChecks(t, onlyResult(t, s, script.ID), 100, "too_even")
	wantChecks(t, onlyResult(t, s, racer.ID), 96.30, "passed")
	wantChecks(t, onlyResult(t, s, checked.ID), 12, "passed")
	if res := onlyResult(t, s, noKeystrokes.ID); res.Consistency != nil || res.CheatCheck != nil {
		t.Errorf("without keystrokes: consistency %v, cheat check %v; want neither", show(res.Consistency), show(res.CheatCheck))
	}

	rescore(t, s, 0)
}

func TestRescoreHandlesMoreThanOneBatch(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	saveResult(t, s, newWordsResult(newPlayer(t, s).ID, "time", 60))
	exec(t, pool, `
		WITH copies AS (
			INSERT INTO results (player_id, mode, test_length, rules_version, wpm, raw_wpm, accuracy, duration_ms)
			SELECT player_id, mode, test_length, rules_version, wpm, raw_wpm, accuracy, duration_ms
			FROM results, generate_series(1, 1000)
			RETURNING id
		)
		INSERT INTO keystrokes (result_id, events, event_count)
		SELECT copies.id, events, event_count FROM copies, keystrokes`)

	rescore(t, s, 1000)
	rescore(t, s, 0)
}

func TestRescoreNamesAResultItCannotRead(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	res := saveResult(t, s, newWordsResult(newPlayer(t, s).ID, "time", 60))
	exec(t, pool, "UPDATE results SET consistency = NULL, cheat_check = NULL")
	exec(t, pool, "UPDATE keystrokes SET events = 'damaged'")

	if n, err := s.Rescore(t.Context()); err == nil || !strings.Contains(err.Error(), res.ID.String()) || n != 0 {
		t.Errorf("Rescore = %d, %v; want 0 and an error naming %s", n, err, res.ID)
	}
}

func TestDatabaseRefusesHalfCheckedResults(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	saveResult(t, s, newWordsResult(newPlayer(t, s).ID, "time", 60))

	for _, column := range []string{"consistency", "cheat_check"} {
		_, err := pool.Exec(t.Context(), "UPDATE results SET "+column+" = NULL")
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); !ok || pgErr.ConstraintName != "results_checked_together" {
			t.Errorf("without %s: %v, want it refused by results_checked_together", column, err)
		}
	}
}
