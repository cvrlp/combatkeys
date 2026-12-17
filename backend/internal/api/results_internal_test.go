package api

import (
	"encoding/base64"
	"encoding/binary"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func TestCursorRoundTrip(t *testing.T) {
	want := store.ResultCursor{CreatedAt: time.Date(2026, 12, 17, 9, 30, 0, 123456000, time.UTC), ID: uuid.New()}
	got, ok := decodeCursor(encodeCursor(want))
	if !ok || !got.CreatedAt.Equal(want.CreatedAt) || got.ID != want.ID {
		t.Errorf("decodeCursor(encodeCursor(%+v)) = %+v, %v; want it back", want, got, ok)
	}
}

func TestCursorRefusesGarbage(t *testing.T) {
	at := func(micros int64) string {
		b := make([]byte, 24)
		binary.BigEndian.PutUint64(b, uint64(micros))
		return base64.RawURLEncoding.EncodeToString(b)
	}
	good := encodeCursor(store.ResultCursor{CreatedAt: time.Now(), ID: uuid.New()})
	for _, s := range []string{"", "AAAA", "!!!!", good + "A", good[:len(good)-1], at(-1), at(math.MinInt64), at(math.MaxInt64)} {
		if c, ok := decodeCursor(s); ok {
			t.Errorf("decodeCursor(%q) = %+v, want it refused", s, c)
		}
	}
}
