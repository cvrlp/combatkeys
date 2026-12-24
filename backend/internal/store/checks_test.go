package store_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func passed() *store.Checks {
	return &store.Checks{Consistency: 90, Verdict: "passed"}
}

func wantChecks(t *testing.T, res store.Result, want *store.Checks) {
	t.Helper()
	var got *store.Checks
	if res.Consistency != nil && res.CheatCheck != nil {
		got = &store.Checks{Consistency: *res.Consistency, Verdict: *res.CheatCheck}
	}
	if show(got) != show(want) {
		t.Errorf("checks %v, want %v", show(got), show(want))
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

func TestChecksAreSavedWithTheResult(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	syncTexts(t, s, textA)
	for name, checks := range map[string]*store.Checks{
		"passed":      {Consistency: 96.3, Verdict: "passed"},
		"failed":      {Consistency: 100, Verdict: "too_even"},
		"not checked": nil,
	} {
		t.Run(name, func(t *testing.T) {
			typist, racer := newPlayer(t, s), newPlayer(t, s)
			r := newWordsResult(typist.ID, "time", 60)
			r.Checks = checks
			wantChecks(t, saveResult(t, s, r), checks)
			wantChecks(t, onlyResult(t, s, typist.ID), checks)

			raced := finisher(racer.ID, 1, 4400)
			raced.Checks = checks
			saveRace(t, s, newRace(raced))
			wantChecks(t, onlyResult(t, s, racer.ID), checks)
		})
	}
}

func TestUncheckedResults(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	unchecked := func() store.Result {
		r := newWordsResult(newPlayer(t, s).ID, "time", 60)
		r.Checks = nil
		return saveResult(t, s, r)
	}
	saveResult(t, s, newWordsResult(newPlayer(t, s).ID, "time", 60))
	noKeystrokes, first, second := unchecked(), unchecked(), unchecked()
	exec(t, pool, "DELETE FROM keystrokes WHERE result_id = $1", noKeystrokes.ID)

	if one, err := s.UncheckedResults(t.Context(), 1); err != nil || len(one) != 1 {
		t.Errorf("with a limit of 1: %v, %v; want one result", one, err)
	}
	found, err := s.UncheckedResults(t.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	var ids []uuid.UUID
	for _, r := range found {
		ids = append(ids, r.ID)
		if r.DurationMs != int64(first.DurationMs) || !slices.Equal(r.Events, sampleEvents) {
			t.Errorf("%+v, want the saved duration and keystrokes", r)
		}
	}
	if !sameIDs(ids, first.ID, second.ID) {
		t.Fatalf("unchecked %v, want %v and %v", ids, first.ID, second.ID)
	}

	failed := store.Checks{Consistency: 100, Verdict: "too_even"}
	changed, err := s.SetChecks(t.Context(), map[uuid.UUID]store.Checks{first.ID: *passed(), second.ID: failed, uuid.New(): failed})
	if err != nil || changed != 2 {
		t.Errorf("SetChecks = %d, %v; want 2 changed", changed, err)
	}
	wantChecks(t, onlyResult(t, s, first.PlayerID), passed())
	wantChecks(t, onlyResult(t, s, second.PlayerID), &failed)
	wantChecks(t, onlyResult(t, s, noKeystrokes.PlayerID), nil)
	if left, err := s.UncheckedResults(t.Context(), 10); err != nil || len(left) != 0 {
		t.Errorf("still unchecked: %v, %v; want none", left, err)
	}
}

func TestUncheckedResultsNameOneTheyCannotRead(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	r := newWordsResult(newPlayer(t, s).ID, "time", 60)
	r.Checks = nil
	res := saveResult(t, s, r)
	exec(t, pool, "UPDATE keystrokes SET events = 'damaged'")

	if found, err := s.UncheckedResults(t.Context(), 10); err == nil || !strings.Contains(err.Error(), res.ID.String()) || len(found) != 0 {
		t.Errorf("UncheckedResults = %v, %v; want an error naming %s", found, err, res.ID)
	}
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
