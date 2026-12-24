package game_test

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func TestJoinSendsRoomState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{})

		annClient := join(t, room, ann)
		want := &racepb.ServerMessage{Body: &racepb.ServerMessage_RoomState{RoomState: &racepb.RoomState{
			Code:         roomCode,
			Phase:        racepb.RacePhase_RACE_PHASE_WAITING,
			HostPlayerId: ann.PlayerID.String(),
			Members:      []*racepb.Member{{PlayerId: ann.PlayerID.String(), Nickname: "Ann"}},
		}}}
		if got := annClient.take(); len(got) != 1 || !proto.Equal(got[0], want) {
			t.Errorf("Ann received %v, want only %v", got, want)
		}

		bobClient := join(t, room, bob)
		annClient.expect(t, "waiting host=Ann members=Ann,Bob")
		bobClient.expect(t, "waiting host=Ann members=Ann,Bob")
	})
}

func TestRoomIsFull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		cfg.MaxPlayers = 2
		room := startRoom(t, cfg, &fakeStore{})
		annClient := join(t, room, ann)
		join(t, room, bob)
		annClient.take()

		catClient := &fakeClient{}
		if err := room.Join(cat, catClient); !errors.Is(err, game.ErrRoomFull) {
			t.Errorf("a third player joining a room for 2: err = %v, want ErrRoomFull", err)
		}
		catClient.expect(t)
		annClient.expect(t)

		newTab := join(t, room, bob)
		newTab.expect(t, "waiting host=Ann members=Ann,Bob")
	})
}

func TestSamePlayerAgainReplacesTheOldClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{})
		oldTab := join(t, room, ann)
		bobClient := join(t, room, bob)
		oldTab.take()
		bobClient.take()

		newTab := join(t, room, ann)
		oldTab.expect(t, "error REPLACED")
		if !oldTab.wasKicked() {
			t.Error("the old tab is still connected")
		}
		newTab.expect(t, "waiting host=Ann members=Ann,Bob")
		bobClient.expect(t, "waiting host=Ann members=Ann,Bob")

		room.Leave(oldTab)
		newTab.expect(t)
		bobClient.expect(t)
	})
}

func TestRenamingTellsTheWholeRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{})
		annClient := join(t, room, ann)
		bobClient := join(t, room, bob)
		annClient.take()
		bobClient.take()

		room.Rename(bobClient, "Bobby")
		annClient.expect(t, "waiting host=Ann members=Ann,Bobby")
		bobClient.expect(t, "waiting host=Ann members=Ann,Bobby")

		room.Leave(bobClient)
		annClient.take()
		room.Rename(bobClient, "Rob")
		annClient.expect(t)
		bobClient.expect(t)
	})
}

func TestTheHostIsTheCreatorOrTheEarliestMember(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{})

		bobClient := join(t, room, bob)
		bobClient.expect(t, "waiting host=Bob members=Bob")
		join(t, room, cat)
		bobClient.expect(t, "waiting host=Bob members=Bob,Cat")
		annClient := join(t, room, ann)
		bobClient.expect(t, "waiting host=Ann members=Bob,Cat,Ann")

		room.Leave(annClient)
		bobClient.expect(t, "waiting host=Bob members=Bob,Cat")
		annClient.take()
		join(t, room, ann)
		bobClient.expect(t, "waiting host=Ann members=Bob,Cat,Ann")
	})
}

func TestOnlyTheHostStarts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{texts: []store.Text{foxText}})
		annClient := join(t, room, ann)
		bobClient := join(t, room, bob)
		annClient.take()
		bobClient.take()

		room.Ready(bobClient, false)
		bobClient.expect(t, "error NOT_HOST")
		annClient.expect(t)

		room.Ready(&fakeClient{}, false)
		annClient.expect(t)
		bobClient.expect(t)
	})
}

func TestReadyStartsTheCountdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		room := startRoom(t, cfg, &fakeStore{texts: []store.Text{foxText}})
		annClient := join(t, room, ann)
		bobClient := join(t, room, bob)
		annClient.take()
		bobClient.take()

		room.Ready(annClient, false)
		bobClient.expect(t, "countdown", "countdown host=Ann members=Ann,Bob")
		got := annClient.take()
		if len(got) != 2 || got[0].GetCountdown() == nil || describe(got[1]) != "countdown host=Ann members=Ann,Bob" {
			t.Fatalf("Ann received %v, want a Countdown and then the countdown RoomState", got)
		}

		countdown := got[0].GetCountdown()
		if _, err := uuid.Parse(countdown.GetRaceId()); err != nil {
			t.Errorf("race ID %q: %v", countdown.GetRaceId(), err)
		}
		if want := time.Now().Add(cfg.Countdown).UnixMilli(); countdown.GetStartAt() != want {
			t.Errorf("start_at = %d, want %d: the countdown from now", countdown.GetStartAt(), want)
		}
		if countdown.GetTextId() != foxText.ID || countdown.GetText() != foxText.Body {
			t.Errorf("text %q %q, want %q %q", countdown.GetTextId(), countdown.GetText(), foxText.ID, foxText.Body)
		}
		if want := []string{ann.PlayerID.String(), bob.PlayerID.String()}; !slices.Equal(countdown.GetParticipantIds(), want) {
			t.Errorf("participants %v, want %v", countdown.GetParticipantIds(), want)
		}

		room.Ready(annClient, false)
		annClient.expect(t, "error WRONG_PHASE")
		bobClient.expect(t)
	})
}

func TestNoTextKeepsTheRoomWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{})
		annClient := join(t, room, ann)
		annClient.take()

		room.Ready(annClient, false)
		annClient.expect(t, "error INTERNAL")
		join(t, room, bob)
		annClient.expect(t, "waiting host=Ann members=Ann,Bob")
	})
}

func TestInfo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		room := startRoom(t, cfg, &fakeStore{})
		expect := func(when string, players int, host string) {
			t.Helper()
			want := game.RoomInfo{Code: roomCode, Players: players, MaxPlayers: cfg.MaxPlayers, Host: host}
			if info, err := room.Info(); err != nil || info != want {
				t.Errorf("%s: Info = %+v, %v; want %+v", when, info, err, want)
			}
		}

		expect("nobody is here", 0, "")
		join(t, room, bob)
		annClient := join(t, room, ann)
		expect("the creator is here", 2, "Ann")
		room.Rename(annClient, "Annie")
		expect("the creator has a new name", 2, "Annie")
		room.Leave(annClient)
		expect("the creator left", 1, "Bob")
	})
}

func TestManyPlayersAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		room := startRoom(t, cfg, &fakeStore{texts: []store.Text{foxText}})

		var players sync.WaitGroup
		for range 50 {
			players.Go(func() {
				c := &fakeClient{}
				err := room.Join(game.Member{PlayerID: uuid.New(), Nickname: "Racer"}, c)
				if err != nil && !errors.Is(err, game.ErrRoomFull) {
					t.Errorf("Join: %v", err)
				}
				room.Ready(c, false)
				room.Keystrokes(c, "", typed("the", 0), time.Now(), 0)
				if info, err := room.Info(); err != nil || info.Players > cfg.MaxPlayers {
					t.Errorf("Info = %+v, %v; want at most %d players", info, err, cfg.MaxPlayers)
				}
				room.Leave(c)
			})
		}
		players.Wait()

		if info, err := room.Info(); err != nil || info.Players != 0 {
			t.Errorf("after everyone left: Info = %+v, %v; want 0 players", info, err)
		}
	})
}

func TestRoomClosesWhenIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		room := startRoom(t, cfg, &fakeStore{})
		expectOpen := func(when string) {
			t.Helper()
			synctest.Wait()
			if _, err := room.Info(); err != nil {
				t.Fatalf("%s: Info: %v, want the room open", when, err)
			}
		}

		time.Sleep(cfg.IdleTimeout - time.Nanosecond)
		expectOpen("just before the timeout, before anyone joined")
		annClient := join(t, room, ann)
		time.Sleep(3 * cfg.IdleTimeout)
		expectOpen("long after the timeout, with a member")

		room.Leave(annClient)
		time.Sleep(cfg.IdleTimeout - time.Nanosecond)
		expectOpen("just before the timeout, after everyone left")
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if _, err := room.Info(); !errors.Is(err, game.ErrRoomClosed) {
			t.Errorf("Info after the timeout: err = %v, want ErrRoomClosed", err)
		}
		if err := room.Join(ann, annClient); !errors.Is(err, game.ErrRoomClosed) {
			t.Errorf("Join after the timeout: err = %v, want ErrRoomClosed", err)
		}
	})
}

func TestRoomNobodyJoinsCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		room := startRoom(t, cfg, &fakeStore{})
		time.Sleep(cfg.IdleTimeout)
		synctest.Wait()
		if _, err := room.Info(); !errors.Is(err, game.ErrRoomClosed) {
			t.Errorf("Info: err = %v, want ErrRoomClosed", err)
		}
	})
}

type buggyClient struct{}

func (buggyClient) Send(*racepb.ServerMessage) { panic("a bug in this room") }

func (buggyClient) Kick(*racepb.ServerMessage) {}

func TestJoiningARoomThatCrashes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{})
		if err := room.Join(ann, buggyClient{}); !errors.Is(err, game.ErrRoomClosed) {
			t.Errorf("Join: err = %v, want ErrRoomClosed", err)
		}
		if _, err := room.Info(); !errors.Is(err, game.ErrRoomClosed) {
			t.Errorf("Info: err = %v, want ErrRoomClosed", err)
		}
		if room.HasSpace() {
			t.Error("HasSpace = true for a room that crashed")
		}
	})
}
