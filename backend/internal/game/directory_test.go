package game_test

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/game"
)

func idleRoom(code string) *game.Room {
	st := &fakeStore{}
	return game.NewRoom(code, uuid.New(), st, st, game.DefaultConfig(), slog.New(slog.DiscardHandler))
}

func TestMemoryDirectory(t *testing.T) {
	var dir game.RoomDirectory = game.NewMemoryDirectory(2)
	first := idleRoom("AAAAAA")

	if err := dir.Create(first); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if room, err := dir.Lookup("AAAAAA"); err != nil || room != first {
		t.Errorf("Lookup = %v, %v; want the room that was created", room, err)
	}
	if err := dir.Create(idleRoom("AAAAAA")); !errors.Is(err, game.ErrCodeTaken) {
		t.Errorf("Create with a code in use: err = %v, want ErrCodeTaken", err)
	}
	if room, _ := dir.Lookup("AAAAAA"); room != first {
		t.Error("a rejected Create replaced the room that had the code")
	}

	if err := dir.Create(idleRoom("BBBBBB")); err != nil {
		t.Fatalf("Create a second room: %v", err)
	}
	if err := dir.Create(idleRoom("CCCCCC")); !errors.Is(err, game.ErrServerFull) {
		t.Errorf("Create past the capacity: err = %v, want ErrServerFull", err)
	}

	dir.Remove("AAAAAA")
	if _, err := dir.Lookup("AAAAAA"); !errors.Is(err, game.ErrRoomNotFound) {
		t.Errorf("Lookup after Remove: err = %v, want ErrRoomNotFound", err)
	}
	if err := dir.Create(idleRoom("CCCCCC")); err != nil {
		t.Errorf("Create after Remove freed a slot: %v", err)
	}
}
