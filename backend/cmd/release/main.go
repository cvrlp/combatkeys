package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func main() {
	if err := run(context.Background(), os.Getenv); err != nil {
		slog.Error("release failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string) error {
	url := getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	texts, err := content.Load()
	if err != nil {
		return err
	}

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	if err := store.Migrate(ctx, pool, slog.Default()); err != nil {
		return err
	}
	if err := store.New(pool).SyncTexts(ctx, texts); err != nil {
		return err
	}
	slog.Info("texts synced", "active", len(texts))
	return nil
}
