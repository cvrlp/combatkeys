package store_test

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var sampleEvents = []engine.Keystroke{
	{Key: "t", T: 0},
	{Key: "x", T: 90},
	{Key: engine.Backspace, T: 180},
	{Key: "h", T: 260},
}

func newResult(playerID uuid.UUID, key string) store.NewResult {
	return store.NewResult{
		PlayerID:       playerID,
		TextID:         textA.ID,
		Mode:           "solo",
		IdempotencyKey: key,
		RulesVersion:   engine.RulesVersion,
		Stats:          engine.Stats{DurationMs: 260, WPM: 92.3, RawWPM: 138.5, Accuracy: 0.6667, Progress: 0.1},
		Events:         sampleEvents,
	}
}

func newPlayer(t *testing.T, s *store.Store) store.Player {
	t.Helper()
	p, _ := createGuest(t, s, time.Now().Add(time.Hour))
	return p
}

func saveResult(t *testing.T, s *store.Store, r store.NewResult) store.Result {
	t.Helper()
	res, created, err := s.SaveResult(t.Context(), r)
	if err != nil || !created {
		t.Fatalf("SaveResult: created %v, err %v; want a new result", created, err)
	}
	return res
}

func countRows(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func openConnections(t *testing.T, pool *pgxpool.Pool, n int) {
	t.Helper()
	conns := make([]*pgxpool.Conn, n)
	for i := range conns {
		c, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		conns[i] = c
	}
	for _, c := range conns {
		c.Release()
	}
}

func resultIDs(results []store.Result) []uuid.UUID {
	ids := make([]uuid.UUID, len(results))
	for i, r := range results {
		ids[i] = r.ID
	}
	return ids
}

func TestSaveResult(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	want := newResult(p.ID, "key-1")

	res := saveResult(t, s, want)
	if res.PlayerID != p.ID || res.TextID != textA.ID || res.Mode != "solo" || res.RulesVersion != engine.RulesVersion ||
		res.Wpm != want.Stats.WPM || res.RawWpm != want.Stats.RawWPM || res.Accuracy != want.Stats.Accuracy ||
		int64(res.DurationMs) != want.Stats.DurationMs || res.VsGhosts ||
		res.IdempotencyKey == nil || *res.IdempotencyKey != "key-1" {
		t.Errorf("saved %+v, want it to match %+v", res, want)
	}

	events, err := s.Keystrokes(ctx, res.ID)
	if err != nil || !slices.Equal(events, want.Events) {
		t.Errorf("Keystrokes = %v, %v; want %v", events, err, want.Events)
	}
	var eventCount int
	if err := pool.QueryRow(ctx, "SELECT event_count FROM keystrokes WHERE result_id = $1", res.ID).Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if eventCount != len(want.Events) {
		t.Errorf("event_count = %d, want %d", eventCount, len(want.Events))
	}

	var status string
	var processedAt *time.Time
	if err := pool.QueryRow(ctx, "SELECT status, processed_at FROM anticheat_jobs WHERE result_id = $1", res.ID).Scan(&status, &processedAt); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || processedAt != nil {
		t.Errorf("anticheat job: status %q, processed_at %v; want pending and not processed", status, processedAt)
	}

	if _, err := s.Keystrokes(ctx, uuid.New()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Keystrokes of an unknown result: err = %v, want ErrNotFound", err)
	}
}

func TestSaveResultIsIdempotent(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	r := newResult(p.ID, "retry-me")

	const attempts = 4
	openConnections(t, pool, attempts)
	ids := make([]uuid.UUID, attempts)
	created := make([]bool, attempts)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			<-start
			res, c, err := s.SaveResult(t.Context(), r)
			if err != nil {
				t.Errorf("attempt %d: %v", i, err)
			}
			ids[i], created[i] = res.ID, c
		})
	}
	close(start)
	wg.Wait()

	news := 0
	for i := range attempts {
		if created[i] {
			news++
		}
		if ids[i] != ids[0] {
			t.Errorf("attempt %d got result %s, attempt 0 got %s", i, ids[i], ids[0])
		}
	}
	if news != 1 {
		t.Errorf("%d attempts created a result, want exactly 1", news)
	}
	for _, table := range []string{"results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 1 {
			t.Errorf("%d rows in %s, want 1", n, table)
		}
	}

	other := newPlayer(t, s)
	if res := saveResult(t, s, newResult(other.ID, "retry-me")); res.ID == ids[0] {
		t.Error("another player's save with the same key returned the first player's result")
	}
}

func TestSaveResultIsAllOrNothing(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)

	_, err := pool.Exec(t.Context(), `
		CREATE FUNCTION fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected failure'; END $$;
		CREATE TRIGGER fail_anticheat_jobs BEFORE INSERT ON anticheat_jobs FOR EACH ROW EXECUTE FUNCTION fail();
	`)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := s.SaveResult(t.Context(), newResult(p.ID, "key-1")); err == nil {
		t.Fatal("SaveResult succeeded although its anticheat job could not be written")
	}
	for _, table := range []string{"results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 0 {
			t.Errorf("%d rows in %s after the failed save, want 0", n, table)
		}
	}
}

func TestResultsByPlayer(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	other := newPlayer(t, s)

	var want []uuid.UUID
	for _, key := range []string{"first", "second", "third"} {
		want = append(want, saveResult(t, s, newResult(p.ID, key)).ID)
	}
	slices.Reverse(want)
	saveResult(t, s, newResult(other.ID, "first"))

	got, err := s.ResultsByPlayer(ctx, p.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(got); !slices.Equal(ids, want) {
		t.Errorf("results %v, want %v: newest first, only this player's", ids, want)
	}

	got, err = s.ResultsByPlayer(ctx, p.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(got); !slices.Equal(ids, want[:2]) {
		t.Errorf("with limit 2: results %v, want %v", ids, want[:2])
	}
}

func TestDeletePlayerRemovesEverything(t *testing.T) {
	t.Parallel()
	s, pool := newStore(t)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	other := newPlayer(t, s)
	saveResult(t, s, newResult(p.ID, "key-1"))
	saveResult(t, s, newResult(other.ID, "key-1"))

	if err := s.DeletePlayer(t.Context(), p.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"players", "sessions", "results", "keystrokes", "anticheat_jobs"} {
		if n := countRows(t, pool, table); n != 1 {
			t.Errorf("%d rows in %s, want 1: only the other player's", n, table)
		}
	}
}
