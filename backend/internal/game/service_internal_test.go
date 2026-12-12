package game

import (
	"errors"
	"log/slog"
	"testing"
	"testing/synctest"

	"github.com/google/uuid"
)

type crowdedDirectory struct {
	*MemoryDirectory
	taken int
}

func (d *crowdedDirectory) Create(r *Room) error {
	if d.taken > 0 {
		d.taken--
		return ErrCodeTaken
	}
	return d.MemoryDirectory.Create(r)
}

func (d *crowdedDirectory) Remove(string) {}

func TestCreatePrivateRoomTriesOtherCodes(t *testing.T) {
	for taken, want := range map[int]error{4: nil, 5: ErrCodeTaken} {
		synctest.Test(t, func(t *testing.T) {
			svc := NewService(nil, DefaultConfig(), slog.New(slog.DiscardHandler))
			svc.rooms = &crowdedDirectory{MemoryDirectory: NewMemoryDirectory(10), taken: taken}
			if _, err := svc.CreatePrivateRoom(uuid.New()); !errors.Is(err, want) {
				t.Errorf("after %d codes in use: err = %v, want %v", taken, err, want)
			}
			synctest.Sleep(svc.cfg.IdleTimeout)
		})
	}
}

func TestARoomThatJustClosedIsNotFound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := NewService(nil, DefaultConfig(), slog.New(slog.DiscardHandler))
		svc.rooms = &crowdedDirectory{MemoryDirectory: NewMemoryDirectory(10)}
		code, err := svc.CreatePrivateRoom(uuid.New())
		if err != nil {
			t.Fatal(err)
		}
		synctest.Sleep(svc.cfg.IdleTimeout)

		if _, err := svc.RoomInfo(code); !errors.Is(err, ErrRoomNotFound) {
			t.Errorf("RoomInfo: err = %v, want ErrRoomNotFound", err)
		}
		if _, err := svc.join(code, Member{PlayerID: uuid.New()}, nil); !errors.Is(err, ErrRoomNotFound) {
			t.Errorf("join: err = %v, want ErrRoomNotFound", err)
		}
	})
}

func TestClosedConnectionsAreForgotten(t *testing.T) {
	svc := NewService(nil, DefaultConfig(), slog.New(slog.DiscardHandler))
	release, _ := svc.AcquireConnection(uuid.New())
	release()
	if len(svc.connections) != 0 {
		t.Errorf("still counting %d players after their connections closed", len(svc.connections))
	}
}
