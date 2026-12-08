package store_test

import (
	"errors"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var (
	textA = content.Text{ID: "text-a", Body: "the quick brown fox", Source: "Test", License: "original"}
	textB = content.Text{ID: "text-b", Body: "jumps over the lazy dog", Source: "Test", License: "original"}
)

func syncTexts(t *testing.T, s *store.Store, texts ...content.Text) {
	t.Helper()
	if err := s.SyncTexts(t.Context(), texts); err != nil {
		t.Fatalf("SyncTexts: %v", err)
	}
}

func textByID(t *testing.T, s *store.Store, id string) store.Text {
	t.Helper()
	text, err := s.TextByID(t.Context(), id)
	if err != nil {
		t.Fatalf("TextByID(%s): %v", id, err)
	}
	return text
}

func TestSyncTexts(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)

	syncTexts(t, s, textA, textB)
	if a := textByID(t, s, textA.ID); !a.Active || a.Body != textA.Body || a.WordCount != 4 {
		t.Errorf("text-a after first sync: %+v, want active with 4 words", a)
	}
	if b := textByID(t, s, textB.ID); !b.Active || b.WordCount != 5 {
		t.Errorf("text-b after first sync: %+v, want active with 5 words", b)
	}

	edited := textA
	edited.Body = "the quick brown fox jumps"
	syncTexts(t, s, edited)
	if a := textByID(t, s, textA.ID); !a.Active || a.Body != edited.Body || a.WordCount != 5 {
		t.Errorf("text-a after editing: %+v, want the new body with 5 words", a)
	}
	if b := textByID(t, s, textB.ID); b.Active {
		t.Error("text-b is still active after it left the list")
	}

	syncTexts(t, s, textA, textB)
	if b := textByID(t, s, textB.ID); !b.Active {
		t.Error("text-b is not active again after it came back")
	}
}

func TestTextByIDUnknown(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)

	if _, err := s.TextByID(t.Context(), "no-such-text"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestRandomText(t *testing.T) {
	t.Parallel()
	s, _ := newStore(t)
	ctx := t.Context()

	if _, err := s.RandomText(ctx, ""); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("with no texts: err = %v, want ErrNotFound", err)
	}

	syncTexts(t, s, textA, textB)
	for range 20 {
		got, err := s.RandomText(ctx, textA.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != textB.ID {
			t.Fatalf("RandomText excluding text-a returned %s, want text-b", got.ID)
		}
	}

	syncTexts(t, s, textA)
	got, err := s.RandomText(ctx, textA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != textA.ID {
		t.Errorf("with only text-a active: got %s, want text-a", got.ID)
	}
}
