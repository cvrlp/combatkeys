package main

import (
	"maps"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func env(url string) func(string) string {
	return func(key string) string {
		if key == "DATABASE_URL" {
			return url
		}
		return ""
	}
}

func TestReleaseMigratesAndLoadsTexts(t *testing.T) {
	t.Parallel()
	pool := storetest.NewEmptyDB(t)
	getenv := env(pool.Config().ConnString())

	if err := run(t.Context(), getenv); err != nil {
		t.Fatalf("first release: %v", err)
	}
	if pending(t, pool) {
		t.Error("migrations are still pending after a release")
	}
	texts, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	want := make(map[string]string)
	for _, text := range texts {
		want[text.ID] = text.Body
	}
	if got := activeTexts(t, pool); !maps.Equal(got, want) {
		t.Errorf("active texts = %v, want %v", got, want)
	}

	before := snapshot(t, pool)
	if err := run(t.Context(), getenv); err != nil {
		t.Fatalf("second release: %v", err)
	}
	if after := snapshot(t, pool); after != before {
		t.Errorf("a second release changed the database from\n%s\nto\n%s", before, after)
	}
}

func TestReleaseNeedsADatabase(t *testing.T) {
	t.Parallel()
	if err := run(t.Context(), env("")); err == nil {
		t.Error("released without a DATABASE_URL")
	}
}

func pending(t *testing.T, pool *pgxpool.Pool) bool {
	t.Helper()
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	migrator, err := store.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	pending, err := migrator.HasPending(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return pending
}

func activeTexts(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	rows, err := pool.Query(t.Context(), "SELECT id, body FROM texts WHERE active")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	texts := make(map[string]string)
	for rows.Next() {
		var id, body string
		if err := rows.Scan(&id, &body); err != nil {
			t.Fatal(err)
		}
		texts[id] = body
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return texts
}

func snapshot(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var all string
	err := pool.QueryRow(t.Context(), `
		SELECT (SELECT string_agg(v::text, E'\n' ORDER BY v.id) FROM goose_db_version v)
		    || E'\n' || (SELECT string_agg(x::text, E'\n' ORDER BY x.id) FROM texts x)`).Scan(&all)
	if err != nil {
		t.Fatal(err)
	}
	return all
}
