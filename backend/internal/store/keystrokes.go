package store

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const (
	keepKeystrokes        = 180 * 24 * time.Hour
	keepCheckedKeystrokes = 30 * 24 * time.Hour
)

func (s *Store) Keystrokes(ctx context.Context, resultID uuid.UUID) ([]engine.Keystroke, error) {
	data, err := s.queries.KeystrokesByResult(ctx, resultID)
	if err != nil {
		return nil, notFound(err)
	}
	return decodeEvents(data)
}

func (s *Store) DeleteExpiredKeystrokes(ctx context.Context, now time.Time) (int64, error) {
	return s.queries.DeleteExpiredKeystrokes(ctx, dbgen.DeleteExpiredKeystrokesParams{
		SavedBefore:     now.Add(-keepKeystrokes),
		ProcessedBefore: now.Add(-keepCheckedKeystrokes),
	})
}

func encodeEvents(events []engine.Keystroke) ([]byte, error) {
	raw, err := json.Marshal(events)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decodeEvents(data []byte) ([]engine.Keystroke, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	var events []engine.Keystroke
	if err := json.Unmarshal(raw, &events); err != nil {
		return nil, err
	}
	return events, nil
}
