package game_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func newService(cfg game.Config) *game.Service {
	st := &fakeStore{texts: []store.Text{foxText}}
	return game.NewService(st, st, cfg, slog.New(slog.DiscardHandler))
}

func createRoom(t *testing.T, svc *game.Service) string {
	t.Helper()
	code, err := svc.CreatePrivateRoom(ann.PlayerID)
	if err != nil {
		t.Fatalf("CreatePrivateRoom: %v", err)
	}
	t.Cleanup(func() { synctest.Sleep(game.DefaultConfig().RejoinTime + game.DefaultConfig().IdleTimeout) })
	return code
}

func TestRoomInfo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := newService(game.DefaultConfig())
		code := createRoom(t, svc)

		want := game.RoomInfo{Code: code, Players: 0, MaxPlayers: 8}
		if info, err := svc.RoomInfo(strings.ToLower(code)); err != nil || info != want {
			t.Errorf("RoomInfo = %+v, %v; want %+v", info, err, want)
		}
		for _, code := range []string{"nope", "AAAAAA"} {
			if _, err := svc.RoomInfo(code); !errors.Is(err, game.ErrRoomNotFound) {
				t.Errorf("RoomInfo(%q): err = %v, want ErrRoomNotFound", code, err)
			}
		}
	})
}

func TestAnIdleRoomMakesSpaceForANewOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		cfg.MaxRooms = 1
		svc := newService(cfg)
		first := createRoom(t, svc)
		if _, err := svc.CreatePrivateRoom(bob.PlayerID); !errors.Is(err, game.ErrServerFull) {
			t.Errorf("a room past the limit: err = %v, want ErrServerFull", err)
		}

		synctest.Sleep(cfg.IdleTimeout)
		if _, err := svc.RoomInfo(first); !errors.Is(err, game.ErrRoomNotFound) {
			t.Errorf("RoomInfo of a closed room: err = %v, want ErrRoomNotFound", err)
		}
		createRoom(t, svc)
	})
}

func TestACrashClosesOnlyItsRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		cfg.MaxRooms = 2
		st := &fakeStore{texts: []store.Text{foxText}}
		var logs bytes.Buffer
		svc := game.NewService(st, st, cfg, slog.New(slog.NewTextHandler(&logs, nil)))
		enter := func(code string, m game.Member) (*game.Room, *fakeClient) {
			t.Helper()
			c := &fakeClient{}
			room, err := svc.Join(code, m, c)
			if err != nil {
				t.Fatalf("%s joining %s: %v", m.Nickname, code, err)
			}
			t.Cleanup(func() { room.Leave(c) })
			return room, c
		}
		crashing, healthy := createRoom(t, svc), createRoom(t, svc)
		room, annClient := enter(crashing, ann)
		_, bobClient := enter(crashing, bob)
		otherRoom, catClient := enter(healthy, cat)
		annClient.take()
		bobClient.take()
		catClient.take()

		st.setBug(true)
		room.Ready(annClient, false)
		for name, c := range map[string]*fakeClient{"Ann": annClient, "Bob": bobClient} {
			c.expect(t, "error ROOM_NOT_FOUND")
			if !c.wasKicked() {
				t.Errorf("%s is still connected to the room that crashed", name)
			}
		}
		for _, want := range []string{"level=ERROR", "a bug in this room", "room=" + crashing, "startCountdown"} {
			if !strings.Contains(logs.String(), want) {
				t.Errorf("the logs don't say %q:\n%s", want, logs.String())
			}
		}
		if _, err := svc.RoomInfo(crashing); !errors.Is(err, game.ErrRoomNotFound) {
			t.Errorf("RoomInfo of the room that crashed: err = %v, want ErrRoomNotFound", err)
		}
		createRoom(t, svc)

		st.setBug(false)
		otherRoom.Ready(catClient, false)
		catClient.expect(t, "countdown", "countdown host=Cat members=Cat")
	})
}

func TestConnectionCap(t *testing.T) {
	svc := newService(game.DefaultConfig())
	var releases []func()
	for i := range 4 {
		release, ok := svc.AcquireConnection(ann.PlayerID)
		if !ok {
			t.Fatalf("connection %d was refused, want 4 allowed", i+1)
		}
		releases = append(releases, release)
	}
	if _, ok := svc.AcquireConnection(ann.PlayerID); ok {
		t.Error("a 5th connection was allowed")
	}
	if _, ok := svc.AcquireConnection(bob.PlayerID); !ok {
		t.Error("another player's connection was refused")
	}

	releases[0]()
	releases[0]()
	if _, ok := svc.AcquireConnection(ann.PlayerID); !ok {
		t.Error("a connection was refused after one closed")
	}
	if _, ok := svc.AcquireConnection(ann.PlayerID); ok {
		t.Error("releasing one connection twice made room for two")
	}
}
