package game_test

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"

	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func enterRoom(t *testing.T, svc *game.Service, code string, m game.Member) (*game.Room, *fakeClient) {
	t.Helper()
	c := &fakeClient{}
	room, err := svc.Join(code, m, c)
	if err != nil {
		t.Fatalf("%s joining %s: %v", m.Nickname, code, err)
	}
	t.Cleanup(func() { room.Leave(c) })
	return room, c
}

func drainInBackground(t *testing.T, svc *game.Service) <-chan error {
	t.Helper()
	drained := make(chan error, 1)
	go func() { drained <- svc.Drain(t.Context()) }()
	synctest.Wait()
	select {
	case err := <-drained:
		t.Fatalf("Drain returned %v while a race was under way", err)
	default:
	}
	return drained
}

func TestADrainClosesRoomsWithoutARaceAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		svc := newService(cfg)
		lobby, done := createRoom(t, svc), createRoom(t, svc)
		_, annClient := enterRoom(t, svc, lobby, ann)
		room, bobClient := enterRoom(t, svc, done, bob)
		room.Ready(bobClient, false)
		synctest.Sleep(cfg.Countdown)
		finish(room, bobClient, 4000)
		annClient.take()
		bobClient.take()
		if svc.Draining() {
			t.Fatal("Draining before the drain")
		}

		if err := svc.Drain(t.Context()); err != nil {
			t.Fatalf("Drain: %v", err)
		}
		for _, c := range []*fakeClient{annClient, bobClient} {
			c.expect(t, "error RESTARTING")
			if !c.wasKicked() {
				t.Error("a member is still connected")
			}
		}
		for _, code := range []string{lobby, done} {
			if _, err := svc.RoomInfo(code); !errors.Is(err, game.ErrRoomNotFound) {
				t.Errorf("RoomInfo after the drain: err = %v, want ErrRoomNotFound", err)
			}
		}
	})
}

func TestADrainWaitsForTheRaceAndItsResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		st := &fakeStore{texts: []store.Text{foxText}}
		svc := game.NewService(st, st, cfg, slog.New(slog.DiscardHandler))
		code := createRoom(t, svc)
		room, annClient := enterRoom(t, svc, code, ann)
		_, bobClient := enterRoom(t, svc, code, bob)
		room.Ready(annClient, false)
		synctest.Sleep(cfg.Countdown)
		annClient.take()

		drained := drainInBackground(t, svc)
		if !svc.Draining() {
			t.Error("not Draining during the drain")
		}
		finish(room, annClient, 4000)
		finish(room, bobClient, 5000)
		if err := <-drained; err != nil {
			t.Fatalf("Drain: %v", err)
		}
		annClient.expect(t, "Ann finished in 4000ms", "Bob finished in 5000ms", "results Ann=1 Bob=2", "finished host=Ann members=Ann,Bob", "error RESTARTING")
		if !annClient.wasKicked() || !bobClient.wasKicked() {
			t.Error("a racer is still connected after the results")
		}
		if len(st.saved) != 1 {
			t.Errorf("%d races saved, want 1", len(st.saved))
		}
	})
}

func TestARacerCanComeBackDuringADrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		svc := newService(cfg)
		code := createRoom(t, svc)
		room, annClient := enterRoom(t, svc, code, ann)
		_, bobClient := enterRoom(t, svc, code, bob)
		room.Ready(annClient, false)
		synctest.Sleep(cfg.Countdown)
		room.Disconnect(bobClient)

		drained := drainInBackground(t, svc)
		_, back := enterRoom(t, svc, code, bob)
		finish(room, annClient, 4000)
		finish(room, back, 5000)
		if err := <-drained; err != nil {
			t.Fatalf("Drain: %v", err)
		}
		got := back.take()
		if len(got) < 3 || describe(got[len(got)-3]) != "results Ann=1 Bob=2" {
			t.Errorf("Bob received %v, want the results before the room closed", got)
		}
	})
}

func TestARaceNobodyStartsEndsTheDrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		svc := newService(cfg)
		code := createRoom(t, svc)
		room, annClient := enterRoom(t, svc, code, ann)
		room.Ready(annClient, false)
		room.Disconnect(annClient)

		drained := drainInBackground(t, svc)
		synctest.Sleep(cfg.Countdown)
		synctest.Wait()
		select {
		case err := <-drained:
			if err != nil {
				t.Fatalf("Drain: %v", err)
			}
		default:
			t.Fatal("the drain still waits after the race was called off")
		}
	})
}

func TestNothingNewOpensDuringADrain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := newService(game.DefaultConfig())
		if err := svc.Drain(t.Context()); err != nil {
			t.Fatalf("Drain: %v", err)
		}
		if !svc.Draining() {
			t.Error("not Draining after the drain")
		}
		if _, err := svc.CreatePrivateRoom(ann.PlayerID); !errors.Is(err, game.ErrDraining) {
			t.Errorf("CreatePrivateRoom: err = %v, want ErrDraining", err)
		}
		if _, err := svc.QuickRace(); !errors.Is(err, game.ErrDraining) {
			t.Errorf("QuickRace: err = %v, want ErrDraining", err)
		}
	})
}

func TestADrainThatTakesTooLongClosesTheConnections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		svc := newService(cfg)
		code := createRoom(t, svc)
		racer := openTab(t, svc, ann)
		racer.enter(t, code)
		racer.send(t, ready())
		synctest.Sleep(cfg.Countdown)

		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		if err := svc.Drain(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Drain: err = %v, want DeadlineExceeded", err)
		}
		racer.expectClosed(t, websocket.StatusServiceRestart, "the server is restarting")
		late := openTab(t, svc, bob)
		late.expectClosed(t, websocket.StatusServiceRestart, "the server is restarting")
	})
}

func TestRoomsOpenedWhileTheDrainStartsAreClosedToo(t *testing.T) {
	t.Parallel()
	svc := newService(game.DefaultConfig())
	var opening sync.WaitGroup
	var mu sync.Mutex
	var opened []string
	for range 50 {
		opening.Go(func() {
			code, err := svc.CreatePrivateRoom(ann.PlayerID)
			switch {
			case errors.Is(err, game.ErrDraining):
			case err != nil:
				t.Errorf("CreatePrivateRoom: %v", err)
			default:
				mu.Lock()
				opened = append(opened, code)
				mu.Unlock()
			}
		})
	}
	if err := svc.Drain(t.Context()); err != nil {
		t.Fatalf("Drain: %v", err)
	}
	opening.Wait()
	for _, code := range opened {
		if _, err := svc.RoomInfo(code); !errors.Is(err, game.ErrRoomNotFound) {
			t.Errorf("room %s is still open after the drain: %v", code, err)
		}
	}
}
