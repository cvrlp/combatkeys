package game_test

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func finish(room *game.Room, c *fakeClient, ms int64) {
	room.Keystrokes(c, c.race(), typed(foxText.Body, ms), c.raceStart().Add(time.Duration(ms)*time.Millisecond), 0)
}

func TestALostConnectionKeepsYourPlace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}}
		room := startRoom(t, game.DefaultConfig(), st)
		annClient, bobClient := join(t, room, ann), join(t, room, bob)
		annClient.take()
		room.Ready(annClient, false)
		countdown := annClient.take()[0].GetCountdown()
		synctest.Sleep(game.DefaultConfig().Countdown)
		bobClient.take()

		keys := typed(foxText.Body, 14000)
		synctest.Sleep(4 * time.Second)
		room.Keystrokes(annClient, annClient.race(), keys[:5], time.Now(), 0)
		synctest.Sleep(100 * time.Millisecond)
		bobClient.expect(t, "progress Ann=5 Bob=0")
		room.Disconnect(annClient)
		synctest.Sleep(10 * time.Second)
		bobClient.expect(t)

		backAgain := join(t, room, ann)
		got := backAgain.take()
		want := &racepb.RaceResumed{Race: countdown, Racers: []*racepb.Member{
			{PlayerId: ann.PlayerID.String(), Nickname: "Ann"},
			{PlayerId: bob.PlayerID.String(), Nickname: "Bob"},
		}}
		for _, k := range keys[:5] {
			want.Keystrokes = append(want.Keystrokes, &racepb.Keystroke{Key: k.Key, T: uint32(k.T)})
		}
		if len(got) != 3 || describe(got[0]) != "racing host=Ann members=Ann,Bob" || !proto.Equal(got[1].GetRaceResumed(), want) || describe(got[2]) != "progress Ann=5 Bob=0" {
			t.Fatalf("Ann received %v, want the RoomState, %v and the progress", got, want)
		}
		if id := got[0].GetRoomState().GetRaceId(); id != countdown.GetRaceId() {
			t.Errorf("the RoomState is about race %q, want %q", id, countdown.GetRaceId())
		}
		bobClient.expect(t, "racing host=Ann members=Ann,Bob")

		room.Keystrokes(backAgain, backAgain.race(), keys[5:], time.Now(), 0)
		room.Leave(bobClient)
		backAgain.expect(t, "Ann finished in 14000ms", "racing host=Ann members=Ann", "results Ann=1 Bob=dnf", "finished host=Ann members=Ann")
		if len(st.saved) != 1 || len(st.saved[0].Participants[0].Events) != len(keys) {
			t.Errorf("saved %+v, want one race with all %d of Ann's keys", st.saved, len(keys))
		}
	})
}

func TestComingBackWithinTheTimeLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
		finish(room, bobClient, 9000)
		room.Disconnect(annClient)
		synctest.Sleep(game.DefaultConfig().RejoinTime - time.Nanosecond)
		bobClient.expect(t, "Bob finished in 9000ms", "progress Ann=0 Bob=19")

		backAgain := join(t, room, ann)
		backAgain.expect(t, "racing host=Ann members=Ann,Bob", `resumed "" racers=Ann,Bob`, "Bob finished in 9000ms", "progress Ann=0 Bob=19")
		synctest.Sleep(game.DefaultConfig().RejoinTime - time.Second)
		backAgain.expect(t)
		finish(room, backAgain, 9000)
		backAgain.expect(t, "Ann finished in 9000ms", "results Bob=1 Ann=2", "finished host=Ann members=Ann,Bob")
	})
}

func TestComingBackTooLate(t *testing.T) {
	t.Run("the race is over", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
			finish(room, bobClient, 9000)
			room.Disconnect(annClient)
			synctest.Sleep(game.DefaultConfig().RejoinTime)
			bobClient.expect(t, "Bob finished in 9000ms", "progress Ann=0 Bob=19", "racing host=Bob members=Bob", "results Bob=1 Ann=dnf", "finished host=Bob members=Bob")

			backAgain := join(t, room, ann)
			backAgain.expect(t, "finished host=Ann members=Bob,Ann", "results Bob=1 Ann=dnf", "error AWAY_TOO_LONG")
		})
	})
	t.Run("the others are still typing", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
			room.Disconnect(annClient)
			synctest.Sleep(game.DefaultConfig().RejoinTime)
			bobClient.expect(t, "racing host=Bob members=Bob")

			backAgain := join(t, room, ann)
			backAgain.expect(t, "racing host=Ann members=Bob,Ann", `resumed "" racers=Ann,Bob`, "progress Ann=0 Bob=0", "error AWAY_TOO_LONG")
			finish(room, backAgain, 9000)
			backAgain.expect(t)
			finish(room, bobClient, 9000)
			backAgain.expect(t, "Bob finished in 9000ms", "results Bob=1 Ann=dnf", "finished host=Ann members=Bob,Ann")
		})
	})
	t.Run("a rematch is running", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText, dogText}})
			finish(room, bobClient, 9000)
			room.Disconnect(annClient)
			synctest.Sleep(game.DefaultConfig().RejoinTime)
			room.Ready(bobClient, false)

			backAgain := join(t, room, ann)
			backAgain.expect(t, "countdown host=Ann members=Bob,Ann")
			synctest.Sleep(game.DefaultConfig().Countdown)
			backAgain.expect(t, "racing host=Ann members=Bob,Ann")
			room.Keystrokes(backAgain, bobClient.race(), typed(dogText.Body, 9000), time.Now().Add(9*time.Second), 0)
			backAgain.expect(t, "error NOT_IN_RACE")
		})
	})
}

func TestALostConnectionDuringTheCountdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startCountdown(t, &fakeStore{texts: []store.Text{foxText}})
		room.Disconnect(annClient)
		synctest.Sleep(2 * time.Second)
		backAgain := join(t, room, ann)
		backAgain.expect(t, "countdown host=Ann members=Ann,Bob", `resumed "" racers=Ann,Bob`, "progress Ann=0 Bob=0")

		room.Disconnect(bobClient)
		synctest.Sleep(game.DefaultConfig().Countdown - 2*time.Second)
		backAgain.expect(t, "racing host=Ann members=Ann,Bob")
		finish(room, backAgain, 9000)
		backAgain.expect(t, "Ann finished in 9000ms")
		bobAgain := join(t, room, bob)
		finish(room, bobAgain, 9500)
		backAgain.expect(t, "racing host=Ann members=Ann,Bob", "Bob finished in 9500ms", "results Ann=1 Bob=2", "finished host=Ann members=Ann,Bob")
	})
}

func TestEveryoneLosesTheConnection(t *testing.T) {
	expectClosedAfter := func(t *testing.T, room *game.Room, wait time.Duration) {
		t.Helper()
		synctest.Sleep(wait - time.Nanosecond)
		if info, err := room.Info(); err != nil || info.Players != 0 {
			t.Errorf("just before the idle timeout: Info = %+v, %v; want an empty room", info, err)
		}
		synctest.Sleep(time.Nanosecond)
		if _, err := room.Info(); !errors.Is(err, game.ErrRoomClosed) {
			t.Errorf("after the idle timeout: err = %v, want ErrRoomClosed", err)
		}
	}
	cfg := game.DefaultConfig()
	t.Run("during the race", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			st := &fakeStore{texts: []store.Text{foxText}}
			room, annClient, bobClient := startRace(t, st)
			room.Disconnect(annClient)
			room.Disconnect(bobClient)
			synctest.Sleep(cfg.RejoinTime - time.Nanosecond)
			if info, err := room.Info(); err != nil || info.Players != 2 {
				t.Errorf("just before the time to come back is over: Info = %+v, %v; want both seats held", info, err)
			}
			expectClosedAfter(t, room, cfg.IdleTimeout+time.Nanosecond)
			if len(st.saved) != 1 || st.saved[0].Participants[0].Position != 0 || st.saved[0].Participants[1].Position != 0 {
				t.Errorf("saved %+v, want one race that nobody finished", st.saved)
			}
		})
	})
	t.Run("during the countdown", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			st := &fakeStore{texts: []store.Text{foxText}}
			room, annClient, bobClient := startCountdown(t, st)
			room.Disconnect(annClient)
			room.Disconnect(bobClient)
			synctest.Sleep(cfg.Countdown)
			catClient := join(t, room, cat)
			catClient.expect(t, "waiting host=Cat members=Cat")
			backAgain := join(t, room, ann)
			backAgain.expect(t, "waiting host=Ann members=Cat,Ann")
			room.Leave(catClient)
			room.Leave(backAgain)
			expectClosedAfter(t, room, cfg.IdleTimeout)
			if len(st.saved) != 0 {
				t.Errorf("saved %v, want nothing from a race that never started", st.saved)
			}
		})
	})
}

func TestAFinisherMayLoseTheConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
		finish(room, annClient, 9000)
		room.Disconnect(annClient)
		bobClient.expect(t, "Ann finished in 9000ms")
		secondTry := join(t, room, ann)
		secondTry.expect(t, "racing host=Ann members=Ann,Bob", `resumed "the quick brown fox" racers=Ann,Bob`, "Ann finished in 9000ms", "progress Ann=19 Bob=0")

		room.Disconnect(secondTry)
		synctest.Sleep(game.DefaultConfig().RejoinTime)
		bobClient.expect(t, "racing host=Ann members=Ann,Bob", "progress Ann=19 Bob=0", "racing host=Bob members=Bob")
		thirdTry := join(t, room, ann)
		thirdTry.expect(t, "racing host=Ann members=Bob,Ann", `resumed "the quick brown fox" racers=Ann,Bob`, "Ann finished in 9000ms", "progress Ann=19 Bob=0")

		room.Disconnect(thirdTry)
		finish(room, bobClient, 9500)
		bobClient.expect(t, "racing host=Ann members=Bob,Ann", "Bob finished in 9500ms", "results Ann=1 Bob=2", "finished host=Bob members=Bob")
		lastTry := join(t, room, ann)
		lastTry.expect(t, "finished host=Ann members=Bob,Ann", "results Ann=1 Bob=2")
	})
}

func TestComingBackToAQuickRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		st := storeWithGhosts(recordedRace(typed(foxText.Body, 6000)))
		room := startPublicRoom(t, st)
		annClient, bobClient := join(t, room, ann), join(t, room, bob)
		synctest.Sleep(cfg.QuickRaceWait)
		annClient.take()
		synctest.Sleep(cfg.Countdown)
		annClient.expect(t, "racing host=nobody members=Ann,Bob")

		expectFull := func(when string) {
			t.Helper()
			if err := room.Join(cat, &fakeClient{}); !errors.Is(err, game.ErrRoomFull) {
				t.Errorf("%s: a stranger joining: err = %v, want ErrRoomFull", when, err)
			}
		}
		room.Disconnect(annClient)
		expectFull("with a seat held")
		secondTry := join(t, room, ann)
		got := secondTry.take()
		if len(got) != 3 || describe(got[1]) != `resumed "" racers=Ann,Bob,Ghost · 38 WPM` || got[1].GetRaceResumed().GetRacers()[2].GetGhostWpm() != 38 {
			t.Fatalf("Ann received %v, want the race with Bob and a ghost at 38 WPM", got)
		}

		room.Disconnect(secondTry)
		synctest.Sleep(cfg.RejoinTime)
		expectFull("after the seat was given up")
		finish(room, bobClient, 16000)
		expectFull("after the race")
		lastTry := join(t, room, ann)
		lastTry.expect(t, "finished host=nobody members=Bob,Ann", "results Ghost · 38 WPM=1 Bob=2 Ann=dnf", "error AWAY_TOO_LONG")
	})
}

func TestAHeldSeatIsTaken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		cfg.MaxPlayers = 2
		room := startRoom(t, cfg, &fakeStore{texts: []store.Text{foxText}})
		annClient, _ := join(t, room, ann), join(t, room, bob)
		room.Ready(annClient, false)
		synctest.Sleep(cfg.Countdown)
		room.Disconnect(annClient)
		if err := room.Join(cat, &fakeClient{}); !errors.Is(err, game.ErrRoomFull) {
			t.Errorf("joining while Ann's seat is held: err = %v, want ErrRoomFull", err)
		}

		synctest.Sleep(cfg.RejoinTime)
		join(t, room, cat)
		if err := room.Join(ann, &fakeClient{}); !errors.Is(err, game.ErrRoomFull) {
			t.Errorf("Ann coming back after Cat took her seat: err = %v, want ErrRoomFull", err)
		}
	})
}

func TestASecondTabTakesOverTheRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, oldTab, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
		keys := typed(foxText.Body, 9000)
		arrived := time.Now().Add(9 * time.Second)
		room.Keystrokes(oldTab, oldTab.race(), keys[:3], arrived, 0)
		newTab := join(t, room, ann)
		oldTab.expect(t, "error REPLACED")
		if !oldTab.wasKicked() {
			t.Error("the old tab is still connected")
		}
		newTab.expect(t, "racing host=Ann members=Ann,Bob", `resumed "the" racers=Ann,Bob`, "progress Ann=3 Bob=0")

		room.Keystrokes(oldTab, oldTab.race(), keys[3:], arrived, 0)
		room.Disconnect(oldTab)
		newTab.expect(t)
		room.Keystrokes(newTab, newTab.race(), keys[3:], arrived, 0)
		finish(room, bobClient, 9500)
		newTab.expect(t, "Ann finished in 9000ms", "Bob finished in 9500ms", "results Ann=1 Bob=2", "finished host=Ann members=Ann,Bob")
	})
}

func TestLeavingOnPurposeGivesUpTheRace(t *testing.T) {
	t.Run("while typing", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
			room.Leave(annClient)
			bobClient.expect(t, "racing host=Bob members=Bob")
			backAgain := join(t, room, ann)
			backAgain.expect(t, "racing host=Ann members=Bob,Ann")
			finish(room, bobClient, 9000)
			backAgain.expect(t, "Bob finished in 9000ms", "results Bob=1 Ann=dnf", "finished host=Ann members=Bob,Ann")
		})
	})
	t.Run("after finishing", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
			finish(room, annClient, 9000)
			room.Leave(annClient)
			bobClient.take()
			backAgain := join(t, room, ann)
			backAgain.expect(t, "racing host=Ann members=Bob,Ann")
			finish(room, bobClient, 9500)
			backAgain.expect(t, "Bob finished in 9500ms", "results Ann=1 Bob=2", "finished host=Ann members=Bob,Ann")
		})
	})
	t.Run("after finishing, on the same connection", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
			finish(room, annClient, 9000)
			room.Leave(annClient)
			if err := room.Join(ann, annClient); err != nil {
				t.Fatal(err)
			}
			bobClient.take()
			room.Disconnect(annClient)
			bobClient.expect(t, "racing host=Bob members=Bob")
		})
	})
	t.Run("in a quick race", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			cfg := game.DefaultConfig()
			room := startPublicRoom(t, &fakeStore{texts: []store.Text{foxText}})
			annClient := join(t, room, ann)
			join(t, room, bob)
			synctest.Sleep(cfg.QuickRaceWait + cfg.Countdown)
			room.Leave(annClient)
			if err := room.Join(ann, &fakeClient{}); !errors.Is(err, game.ErrRoomFull) {
				t.Errorf("coming back after leaving: err = %v, want ErrRoomFull", err)
			}
		})
	})
}

func TestTheReasonYouAreOutIsRepeated(t *testing.T) {
	tests := map[string]struct {
		getOut func(room *game.Room, c *fakeClient)
		want   string
	}{
		"rejected keystrokes": {func(room *game.Room, c *fakeClient) {
			room.Keystrokes(c, c.race(), []engine.Keystroke{{Key: "too long", T: 100}}, time.Now(), 0)
		}, "error REJECTED_KEYSTROKES"},
		"stopped typing": {func(*game.Room, *fakeClient) {
			synctest.Sleep(game.DefaultConfig().TypingTimeout - time.Second)
		}, "error STOPPED_TYPING"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
				synctest.Sleep(time.Second)
				room.Keystrokes(bobClient, bobClient.race(), typed("the", 1000), time.Now(), 0)
				bobClient.take()
				test.getOut(room, annClient)
				messages := annClient.take()
				if len(messages) == 0 || describe(messages[len(messages)-1]) != test.want {
					t.Fatalf("Ann received %v, want %q last", messages, test.want)
				}

				room.Disconnect(annClient)
				bobMessages := bobClient.take()
				if len(bobMessages) == 0 || describe(bobMessages[len(bobMessages)-1]) != "racing host=Bob members=Bob" {
					t.Errorf("Bob received %v, want Ann gone at once because she is out", bobMessages)
				}
				backAgain := join(t, room, ann)
				backAgain.expect(t, "racing host=Ann members=Bob,Ann", `resumed "" racers=Ann,Bob`, "progress Ann=0 Bob=3", test.want)
			})
		})
	}
}

func TestTheTypingLimitKeepsRunningWhileYouAreGone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
		synctest.Sleep(cfg.TypingTimeout - 5*time.Second)
		room.Keystrokes(bobClient, bobClient.race(), typed("the", 1000), time.Now(), 0)
		room.Disconnect(annClient)
		synctest.Sleep(6 * time.Second)

		backAgain := join(t, room, ann)
		backAgain.expect(t, "racing host=Ann members=Ann,Bob", `resumed "" racers=Ann,Bob`, "progress Ann=0 Bob=3", "error STOPPED_TYPING")
	})
}

func TestLosingTheConnectionOutsideARace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{texts: []store.Text{foxText}})
		annClient, bobClient := join(t, room, ann), join(t, room, bob)
		bobClient.take()
		room.Disconnect(annClient)
		bobClient.expect(t, "waiting host=Bob members=Bob")

		room.Ready(bobClient, false)
		spectator := join(t, room, cat)
		bobClient.take()
		room.Disconnect(spectator)
		bobClient.expect(t, "countdown host=Bob members=Bob")
		synctest.Sleep(game.DefaultConfig().Countdown)
		finish(room, bobClient, 9000)
		bobClient.take()

		room.Disconnect(bobClient)
		if info, err := room.Info(); err != nil || info.Players != 0 {
			t.Errorf("Info = %+v, %v; want an empty room right after the last one dropped", info, err)
		}
		backAgain := join(t, room, bob)
		backAgain.expect(t, "finished host=Bob members=Bob", "results Bob=1")
	})
}
