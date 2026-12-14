package game_test

import (
	"errors"
	"log/slog"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func startPublicRoom(t *testing.T, st game.Store) *game.Room {
	t.Helper()
	return runRoom(t, game.NewPublicRoom(roomCode, st, game.DefaultConfig(), slog.New(slog.DiscardHandler)))
}

func (c *fakeClient) expectWait(t *testing.T, want time.Duration, members string) {
	t.Helper()
	got := c.take()
	if len(got) == 0 {
		t.Fatalf("no messages, want a RoomState that starts in %v", want)
	}
	last := got[len(got)-1]
	if state := "waiting host=nobody members=" + members; describe(last) != state {
		t.Errorf("last message %q, want %q", describe(last), state)
	}
	if startsIn := time.Until(time.UnixMilli(last.GetRoomState().GetStartsAt())); startsIn != want {
		t.Errorf("the race starts in %v, want %v", startsIn, want)
	}
}

func TestAQuickRaceWaitsForOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := storeWithGhosts(recordedRace(typed(foxText.Body, 6000)), recordedRace(typed(foxText.Body, 7000)), recordedRace(typed(foxText.Body, 8000)))
		room := startPublicRoom(t, st)
		synctest.Sleep(time.Minute)

		annClient := join(t, room, ann)
		annClient.expectWait(t, 5*time.Second, "Ann")
		synctest.Sleep(2 * time.Second)
		bobClient := join(t, room, bob)
		annClient.expectWait(t, 3*time.Second, "Ann,Bob")
		bobClient.expectWait(t, 3*time.Second, "Ann,Bob")

		synctest.Sleep(3*time.Second - time.Nanosecond)
		annClient.expect(t)
		synctest.Sleep(time.Nanosecond)
		got := annClient.take()
		if len(got) != 2 || describe(got[1]) != "countdown host=nobody members=Ann,Bob" {
			t.Fatalf("Ann received %v, want a Countdown and the RoomState", got)
		}
		if ghosts := len(got[0].GetCountdown().GetGhosts()); ghosts != 2 {
			t.Errorf("%d ghosts fill the race, want 2", ghosts)
		}
		if state := got[1].GetRoomState(); state.GetStartsAt() != 0 || state.GetHostPlayerId() != "" {
			t.Errorf("starts_at %d, host %q; want neither once the countdown runs", state.GetStartsAt(), state.GetHostPlayerId())
		}
	})
}

func TestAFullQuickRaceStartsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := storeWithGhosts(recordedRace(typed(foxText.Body, 6000)))
		room := startPublicRoom(t, st)
		clients := []*fakeClient{join(t, room, ann), join(t, room, bob), join(t, room, cat)}
		for _, c := range clients {
			c.take()
		}

		danClient := join(t, room, dan)
		for _, c := range append(clients, danClient) {
			c.expect(t, "waiting host=nobody members=Ann,Bob,Cat,Dan", "countdown", "countdown host=nobody members=Ann,Bob,Cat,Dan")
		}
		if len(st.queries) != 0 {
			t.Errorf("looked for ghosts %v, want none in a full race", st.queries)
		}
		synctest.Sleep(game.DefaultConfig().Countdown)
		danClient.expect(t, "racing host=nobody members=Ann,Bob,Cat,Dan")
		synctest.Sleep(game.DefaultConfig().QuickRaceWait)
		danClient.expect(t)
	})
}

func TestAnEmptyQuickRaceStopsItsClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}}
		room := startPublicRoom(t, st)
		annClient := join(t, room, ann)
		bobClient := join(t, room, bob)
		synctest.Sleep(time.Second)
		room.Leave(annClient)
		bobClient.expectWait(t, 4*time.Second, "Bob")
		room.Leave(bobClient)

		synctest.Sleep(time.Minute)
		if !room.HasSpace() || len(st.queries) != 0 {
			t.Errorf("has space: %v, ghost queries: %v; want an empty room that started nothing", room.HasSpace(), st.queries)
		}
		catClient := join(t, room, cat)
		catClient.expectWait(t, 5*time.Second, "Cat")
	})
}

func TestNobodyJoinsAQuickRaceUnderWay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startPublicRoom(t, &fakeStore{texts: []store.Text{foxText}})
		annClient := join(t, room, ann)
		if !room.HasSpace() {
			t.Error("no space while waiting with one person")
		}

		cfg := game.DefaultConfig()
		for _, stage := range []struct {
			name string
			wait time.Duration
		}{
			{"countdown", cfg.QuickRaceWait},
			{"racing", cfg.Countdown},
			{"finished", cfg.TypingTimeout},
		} {
			synctest.Sleep(stage.wait)
			messages := annClient.take()
			if len(messages) == 0 || describe(messages[len(messages)-1]) != stage.name+" host=nobody members=Ann" {
				t.Fatalf("Ann received %v, want %s last", messages, stage.name)
			}
			if room.HasSpace() {
				t.Errorf("%s: the room has space, want none", stage.name)
			}
			if err := room.Join(bob, &fakeClient{}); !errors.Is(err, game.ErrRoomFull) {
				t.Errorf("%s: joining: err = %v, want ErrRoomFull", stage.name, err)
			}
		}

		newTab := join(t, room, ann)
		newTab.expect(t, "finished host=nobody members=Ann")
	})
}

func TestAQuickRaceHasNoHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startPublicRoom(t, &fakeStore{texts: []store.Text{foxText}})
		annClient := join(t, room, ann)
		annClient.take()
		room.Ready(annClient, true)
		annClient.expect(t, "error NOT_HOST")
	})
}

func TestAQuickRaceThatCannotStartWaitsAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{}
		room := startPublicRoom(t, st)
		var clients []*fakeClient
		for _, m := range []game.Member{ann, bob, cat, dan} {
			clients = append(clients, join(t, room, m))
		}
		waiting := "waiting host=nobody members=Ann,Bob,Cat,Dan"
		danClient := clients[3]
		danClient.expect(t, waiting, "error INTERNAL", waiting)

		synctest.Sleep(5*time.Second - time.Nanosecond)
		danClient.expect(t)
		synctest.Sleep(time.Nanosecond)
		got := danClient.take()
		if len(got) != 2 || describe(got[0]) != "error INTERNAL" || describe(got[1]) != waiting {
			t.Fatalf("Dan received %v, want one more error and the RoomState", got)
		}
		if startsIn := time.Until(time.UnixMilli(got[1].GetRoomState().GetStartsAt())); startsIn != 5*time.Second {
			t.Errorf("the next try is in %v, want 5s", startsIn)
		}

		st.setTexts(foxText)
		synctest.Sleep(5 * time.Second)
		danClient.expect(t, "countdown", "countdown host=nobody members=Ann,Bob,Cat,Dan")
	})
}

func TestAQuickRaceWithoutItsRacersWaitsAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		room := startPublicRoom(t, &fakeStore{texts: []store.Text{foxText, dogText}})
		join(t, room, ann)
		synctest.Sleep(cfg.QuickRaceWait)
		newTab := join(t, room, ann)
		synctest.Sleep(cfg.Countdown)
		newTab.expectWait(t, cfg.QuickRaceWait, "Ann")

		synctest.Sleep(cfg.QuickRaceWait)
		newTab.expect(t, "countdown", "countdown host=nobody members=Ann")
		room.Leave(newTab)
		synctest.Sleep(cfg.Countdown)
		if !room.HasSpace() {
			t.Error("no space after everyone left during the countdown")
		}
		bobClient := join(t, room, bob)
		bobClient.expectWait(t, cfg.QuickRaceWait, "Bob")
	})
}

func TestAQuickRaceIsSavedAsPublic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		st := &fakeStore{texts: []store.Text{foxText}}
		room := startPublicRoom(t, st)
		annClient := join(t, room, ann)
		synctest.Sleep(cfg.QuickRaceWait + cfg.Countdown + 9*time.Second)
		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9000), time.Now(), 0)
		synctest.Wait()
		if len(st.saved) != 1 || st.saved[0].Kind != "public" || st.saved[0].Participants[0].Position != 1 {
			t.Errorf("saved %+v, want one public race that Ann won", st.saved)
		}
	})
}

func quickRace(t *testing.T, svc *game.Service) game.RoomInfo {
	t.Helper()
	info, err := svc.QuickRace()
	if err != nil {
		t.Fatalf("QuickRace: %v", err)
	}
	return info
}

func TestVisitorsShareTheOpenRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		svc := newService(cfg)
		first := quickRace(t, svc)
		if want := (game.RoomInfo{Code: first.Code, MaxPlayers: 4}); first != want {
			t.Errorf("QuickRace = %+v, want %+v", first, want)
		}
		c := &fakeClient{}
		room, err := svc.Join(first.Code, ann, c)
		if err != nil {
			t.Fatal(err)
		}
		if second := quickRace(t, svc); second.Code != first.Code || second.Players != 1 {
			t.Errorf("the second visitor gets %+v, want %s with Ann in it", second, first.Code)
		}
		if _, err := svc.RoomInfo(first.Code); !errors.Is(err, game.ErrRoomNotFound) {
			t.Errorf("RoomInfo of a quick race: err = %v, want ErrRoomNotFound", err)
		}

		synctest.Sleep(cfg.QuickRaceWait)
		third := quickRace(t, svc)
		if third.Code == first.Code {
			t.Error("a visitor was sent to a race whose countdown has started")
		}
		room.Leave(c)
		synctest.Sleep(cfg.IdleTimeout)
		if fourth := quickRace(t, svc); fourth.Code == third.Code {
			t.Error("a visitor was sent to a room that has closed")
		}
		synctest.Sleep(cfg.IdleTimeout)
	})
}

func TestManyVisitorsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		svc := newService(cfg)
		t.Cleanup(func() { synctest.Sleep(cfg.IdleTimeout) })
		var mu sync.Mutex
		seated := make(map[string]int)
		var visitors sync.WaitGroup
		for range 20 {
			visitors.Go(func() {
				c := &fakeClient{}
				m := game.Member{PlayerID: uuid.New(), Nickname: "Racer"}
				for {
					info, err := svc.QuickRace()
					if err != nil {
						t.Errorf("QuickRace: %v", err)
						return
					}
					room, err := svc.Join(info.Code, m, c)
					if errors.Is(err, game.ErrRoomFull) {
						continue
					}
					if err != nil {
						t.Errorf("Join: %v", err)
						return
					}
					t.Cleanup(func() { room.Leave(c) })
					mu.Lock()
					seated[info.Code]++
					mu.Unlock()
					return
				}
			})
		}
		visitors.Wait()

		if len(seated) != 5 {
			t.Errorf("20 visitors sit in %v, want 5 full races", seated)
		}
		for code, people := range seated {
			if people != 4 {
				t.Errorf("%s has %d people, want 4", code, people)
			}
		}
	})
}
