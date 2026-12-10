package store

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

func TestEncodeDecodeEvents(t *testing.T) {
	t.Parallel()
	events := make([]engine.Keystroke, 500)
	for i := range events {
		events[i] = engine.Keystroke{Key: string(rune('a' + i%26)), T: int64(i) * 90}
	}

	encoded, err := encodeEvents(events)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeEvents(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(decoded, events) {
		t.Error("the decoded events differ from the originals")
	}

	plain, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) >= len(plain) {
		t.Errorf("encoded to %d bytes, want fewer than the %d bytes of plain JSON", len(encoded), len(plain))
	}

	if _, err := decodeEvents([]byte("not gzip")); err == nil {
		t.Error("decoding bytes that aren't gzip succeeded")
	}
}
