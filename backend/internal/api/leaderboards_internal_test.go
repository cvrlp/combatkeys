package api

import (
	"testing"
	"time"
)

func TestStartOfToday(t *testing.T) {
	for _, c := range []struct{ now, want time.Time }{
		{time.Date(2026, 12, 19, 15, 59, 59, 0, time.UTC), time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC)},
		{time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC), time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC)},
		{time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC), time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)},
		{time.Date(2026, 12, 19, 8, 0, 0, 0, time.FixedZone("UTC-8", -8*3600)), time.Date(2026, 12, 19, 16, 0, 0, 0, time.UTC)},
	} {
		if got := startOfToday(c.now); !got.Equal(c.want) {
			t.Errorf("startOfToday(%v) = %v, want %v", c.now, got.UTC(), c.want)
		}
	}
}
