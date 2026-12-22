package storetest

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const image = "postgres:17-alpine"

const templateDB = "combatkeys"

var (
	setupOnce sync.Once
	setupErr  error
	baseURL   *url.URL
	admin     *pgxpool.Pool

	createMu sync.Mutex
)

func NewDB(t testing.TB) *pgxpool.Pool {
	t.Helper()
	return newDB(t, templateDB)
}

func NewEmptyDB(t testing.TB) *pgxpool.Pool {
	t.Helper()
	return newDB(t, "template0")
}

func newDB(t testing.TB, template string) *pgxpool.Pool {
	t.Helper()
	setupOnce.Do(func() { setupErr = setup(context.Background()) })
	if setupErr != nil {
		t.Fatalf("storetest: %v", setupErr)
	}

	ctx := context.Background()
	name := "test_" + strings.ToLower(rand.Text())

	createMu.Lock()
	_, err := admin.Exec(ctx, "CREATE DATABASE "+name+" TEMPLATE "+template)
	createMu.Unlock()
	if err != nil {
		t.Fatalf("storetest: create database: %v", err)
	}

	pool, err := pgxpool.New(ctx, databaseURL(name))
	if err != nil {
		t.Fatalf("storetest: connect: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("storetest: drop database: %v", err)
		}
	})
	return pool
}

func setup(ctx context.Context) error {
	container, err := postgres.Run(ctx, image,
		postgres.WithDatabase(templateDB),
		postgres.WithUsername("combatkeys"),
		postgres.WithPassword("combatkeys"),
		postgres.BasicWaitStrategies(),
		testcontainers.WithCmd("postgres", "-c", "fsync=off"),
	)
	if err != nil {
		return fmt.Errorf("start postgres: %w", err)
	}
	connString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return err
	}
	if baseURL, err = url.Parse(connString); err != nil {
		return err
	}

	if err := migrateTemplate(ctx); err != nil {
		return err
	}

	admin, err = pgxpool.New(ctx, databaseURL("postgres"))
	return err
}

func migrateTemplate(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, databaseURL(templateDB))
	if err != nil {
		return err
	}
	defer pool.Close()
	return store.Migrate(ctx, pool, slog.New(slog.DiscardHandler))
}

func databaseURL(name string) string {
	u := *baseURL
	u.Path = "/" + name
	return u.String()
}
