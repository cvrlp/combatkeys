package retention

import (
	"context"
	"log/slog"
	"time"
)

type Store interface {
	DeleteExpiredKeystrokes(ctx context.Context, now time.Time) (int64, error)
}

func Run(ctx context.Context, st Store, every time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		rows, err := st.DeleteExpiredKeystrokes(ctx, time.Now())
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			log.Error("could not delete old keystrokes", "err", err)
		default:
			log.Info("deleted old keystrokes", "rows", rows)
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}
