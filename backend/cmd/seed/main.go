package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}

	texts, err := content.Load()
	if err != nil {
		return err
	}
	if len(texts) == 0 {
		return errors.New("texts.json has no texts")
	}
	for _, text := range texts {
		if err := engine.ValidateText(text.Body); err != nil {
			return fmt.Errorf("text %s: %w", text.ID, err)
		}
	}

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	if err := store.New(pool).SyncTexts(ctx, texts); err != nil {
		return err
	}
	slog.Info("texts synced", "active", len(texts))
	return nil
}
