package store_test

import (
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func TestMigrationsRoundTrip(t *testing.T) {
	ctx := t.Context()
	pool := storetest.NewDB(t)

	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	migrator, err := store.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}

	s := store.New(pool)
	syncTexts(t, s, textA)
	p := newPlayer(t, s)
	saveResult(t, s, newWordsResult(p.ID, "time", 60))
	saveRace(t, s, newRace(ghost(record(t, s, p, textA, 60), 1, 30_000), finisher(p.ID, 2, 41_500)))

	if _, err := migrator.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if got := tableNames(t, pool); len(got) != 0 {
		t.Fatalf("tables left after migrating down: %v", got)
	}

	if _, err := migrator.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	want := []string{"anticheat_jobs", "ghost_pool", "keystrokes", "players", "race_participants", "races", "results", "sessions", "texts"}
	if got := tableNames(t, pool); !slices.Equal(got, want) {
		t.Errorf("tables after migrating up:\n got %v\nwant %v", got, want)
	}
}

func tableNames(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), `
		SELECT table_name FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name <> 'goose_db_version'
		ORDER BY table_name`)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestEarlierAccountsSignedUpWhenTheyFirstCame(t *testing.T) {
	ctx := t.Context()
	pool := storetest.NewDB(t)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	migrator, err := store.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	s := store.New(pool)
	ann := signedUp(t, s, "uid-ann", "Ann")
	guest := newPlayer(t, s)

	if _, err := migrator.DownTo(ctx, 8); err != nil {
		t.Fatalf("down to 8: %v", err)
	}
	if _, err := migrator.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	for _, c := range []struct {
		name string
		p    store.Player
		want *time.Time
	}{
		{"the account", ann, &ann.CreatedAt},
		{"the guest", guest, nil},
	} {
		var got *time.Time
		if err := pool.QueryRow(ctx, "SELECT signed_up_at FROM players WHERE id = $1", c.p.ID).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if (got == nil) != (c.want == nil) || got != nil && !got.Equal(*c.want) {
			t.Errorf("%s signed up at %v, want %v", c.name, got, c.want)
		}
	}
}
