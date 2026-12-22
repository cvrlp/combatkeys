package retention_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/retention"
)

const day = 24 * time.Hour

type fakeStore struct {
	calls  []time.Time
	delete func(ctx context.Context, call int) (int64, error)
}

func (f *fakeStore) DeleteExpiredKeystrokes(ctx context.Context, now time.Time) (int64, error) {
	f.calls = append(f.calls, now)
	return f.delete(ctx, len(f.calls))
}

func start(ctx context.Context, st retention.Store) (logs *bytes.Buffer, done chan struct{}) {
	logs, done = &bytes.Buffer{}, make(chan struct{})
	go func() {
		defer close(done)
		retention.Run(ctx, st, day, slog.New(slog.NewTextHandler(logs, nil)))
	}()
	return logs, done
}

func TestRunDeletesAtOnceAndThenEveryDay(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		st := &fakeStore{delete: func(context.Context, int) (int64, error) { return 3, nil }}
		begin := time.Now()
		logs, done := start(ctx, st)

		time.Sleep(2*day + time.Hour)
		synctest.Wait()
		cancel()
		<-done

		if want := []time.Time{begin, begin.Add(day), begin.Add(2 * day)}; !slices.EqualFunc(st.calls, want, time.Time.Equal) {
			t.Errorf("deleted at %v, want %v", st.calls, want)
		}
		if n := strings.Count(logs.String(), "level=INFO msg=\"deleted old keystrokes\" rows=3"); n != 3 {
			t.Errorf("logged %d deletions, want 3:\n%s", n, logs)
		}
	})
}

func TestRunTriesAgainTheNextDay(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		st := &fakeStore{delete: func(_ context.Context, call int) (int64, error) {
			if call == 1 {
				return 0, errors.New("the database is down")
			}
			return 0, nil
		}}
		logs, done := start(ctx, st)

		time.Sleep(day + time.Hour)
		synctest.Wait()
		cancel()
		<-done

		if len(st.calls) != 2 {
			t.Errorf("tried %d times, want 2", len(st.calls))
		}
		if n := strings.Count(logs.String(), "level=ERROR"); n != 1 || !strings.Contains(logs.String(), "the database is down") {
			t.Errorf("logged %d errors, want the one from the first day:\n%s", n, logs)
		}
	})
}

func TestStoppingDuringADeleteIsNotAnError(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		st := &fakeStore{delete: func(ctx context.Context, _ int) (int64, error) {
			<-ctx.Done()
			return 0, ctx.Err()
		}}
		logs, done := start(ctx, st)

		synctest.Wait()
		cancel()
		<-done

		if len(st.calls) != 1 || logs.Len() != 0 {
			t.Errorf("%d deletes and these logs, want 1 and none:\n%s", len(st.calls), logs)
		}
	})
}
