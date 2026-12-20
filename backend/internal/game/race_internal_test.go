package game

import (
	"testing"
	"time"
	"unsafe"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func afterTheClockIsSetBack(t time.Time, seconds uint64) time.Time {
	const secondsShift = 30
	*(*uint64)(unsafe.Pointer(&t)) += seconds << secondsShift
	return t
}

func TestARaceEndsAfterItStartsWhenTheClockIsSetBack(t *testing.T) {
	now := time.Now()
	startAt := afterTheClockIsSetBack(now, 3600)
	if ahead := startAt.Round(0).Sub(now.Round(0)); ahead != time.Hour || startAt.Sub(now) != 0 {
		t.Fatalf("the start is %v ahead on the clock and %v ahead in real time, want 1h and 0", ahead, startAt.Sub(now))
	}
	rc := newRace(store.Text{Body: "the"}, startAt, nil, nil)

	got := rc.record("K7M2QX", "private", nil)
	if took := got.FinishedAt.Round(0).Sub(got.StartedAt.Round(0)); took < 0 || took > time.Minute {
		t.Errorf("the race took %v, want the few moments it really took", took)
	}
}
