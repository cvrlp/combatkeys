package store_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const day = 24 * time.Hour

func scanTime(t *testing.T, pool *pgxpool.Pool, query string, id uuid.UUID) time.Time {
	t.Helper()
	var at time.Time
	if err := pool.QueryRow(t.Context(), query, id).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

func savedAt(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) time.Time {
	t.Helper()
	return scanTime(t, pool, "SELECT created_at FROM keystrokes WHERE result_id = $1", id)
}

func processJob(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) time.Time {
	t.Helper()
	return scanTime(t, pool, `UPDATE anticheat_jobs SET status = 'processed', processed_at = now() + interval '10 days'
		WHERE result_id = $1 RETURNING processed_at`, id)
}

func TestExpiredKeystrokesAreDeleted(t *testing.T) {
	t.Parallel()
	pending := func(t *testing.T, s *store.Store, pool *pgxpool.Pool) (uuid.UUID, time.Time) {
		id := record(t, s, newPlayer(t, s), textA, 60).ID
		return id, savedAt(t, pool, id)
	}
	processed := func(t *testing.T, s *store.Store, pool *pgxpool.Pool) (uuid.UUID, time.Time) {
		id := record(t, s, newPlayer(t, s), textA, 60).ID
		return id, processJob(t, pool, id)
	}
	ghostRun := func(t *testing.T, s *store.Store, pool *pgxpool.Pool) (uuid.UUID, time.Time) {
		id := record(t, s, newGhostPlayer(t, s), textA, 60).ID
		processJob(t, pool, id)
		return id, savedAt(t, pool, id)
	}
	withdrawnGhostRun := func(t *testing.T, s *store.Store, pool *pgxpool.Pool) (uuid.UUID, time.Time) {
		p := newGhostPlayer(t, s)
		id := record(t, s, p, textA, 60).ID
		answer(t, s, p, false)
		return id, savedAt(t, pool, id)
	}
	privateRace := func(t *testing.T, s *store.Store, pool *pgxpool.Pool) (uuid.UUID, time.Time) {
		p := newGhostPlayer(t, s)
		saveRace(t, s, newRace(finisher(p.ID, 1, 30_000)))
		results, err := s.ResultsByPlayer(t.Context(), p.ID, store.ResultFilter{Limit: 1})
		if err != nil || len(results) != 1 {
			t.Fatalf("the race's results: %v, %v; want one", results, err)
		}
		return results[0].ID, savedAt(t, pool, results[0].ID)
	}
	wordTest := func(t *testing.T, s *store.Store, pool *pgxpool.Pool) (uuid.UUID, time.Time) {
		id := saveResult(t, s, newWordsResult(newGhostPlayer(t, s).ID, "time", 60)).ID
		return id, savedAt(t, pool, id)
	}

	for _, c := range []struct {
		name    string
		save    func(*testing.T, *store.Store, *pgxpool.Pool) (uuid.UUID, time.Time)
		after   time.Duration
		deleted bool
	}{
		{"unchecked for 179 days", pending, 179 * day, false},
		{"unchecked for 181 days", pending, 181 * day, true},
		{"checked 29 days ago", processed, 29 * day, false},
		{"checked 31 days ago", processed, 31 * day, true},
		{"a possible ghost", ghostRun, 200 * day, false},
		{"a ghost its player took back", withdrawnGhostRun, 181 * day, true},
		{"a private race of a player who agreed", privateRace, 181 * day, true},
		{"a word test of a player who agreed", wordTest, 181 * day, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, pool := newStore(t)
			syncTexts(t, s, textA)
			id, from := c.save(t, s, pool)

			n, err := s.DeleteExpiredKeystrokes(t.Context(), from.Add(c.after))
			if err != nil {
				t.Fatalf("DeleteExpiredKeystrokes: %v", err)
			}
			if want := map[bool]int64{true: 1, false: 0}[c.deleted]; n != want {
				t.Errorf("deleted %d rows, want %d", n, want)
			}
			if _, err := s.Keystrokes(t.Context(), id); errors.Is(err, store.ErrNotFound) != c.deleted {
				t.Errorf("reading the keystrokes gives %v, want them deleted: %v", err, c.deleted)
			}
			for _, table := range []string{"results", "anticheat_jobs"} {
				if n := countRows(t, pool, table); n != 1 {
					t.Errorf("%d rows left in %s, want 1", n, table)
				}
			}
		})
	}
}

func TestDeletingKeystrokesLeavesTheOthers(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	old, checked, recent := record(t, s, newPlayer(t, s), textA, 60), record(t, s, newPlayer(t, s), textA, 70), record(t, s, newPlayer(t, s), textA, 80)
	if _, err := pool.Exec(t.Context(), "UPDATE keystrokes SET created_at = now() - interval '181 days' WHERE result_id = $1", old.ID); err != nil {
		t.Fatal(err)
	}
	now := processJob(t, pool, checked.ID).Add(31 * day)

	if n, err := s.DeleteExpiredKeystrokes(t.Context(), now); err != nil || n != 2 {
		t.Errorf("deleted %d, %v; want the old one and the checked one", n, err)
	}
	if _, err := s.Keystrokes(t.Context(), recent.ID); err != nil {
		t.Errorf("the recent keystrokes: %v", err)
	}
}
