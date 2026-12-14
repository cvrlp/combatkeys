package game_test

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const second = int64(1000)

func recordedRace(keys []engine.Keystroke) store.Recording {
	return store.Recording{ResultID: uuid.New(), Mode: "race", Events: keys}
}

func recordedSolo(keys []engine.Keystroke) store.Recording {
	solo := make([]engine.Keystroke, len(keys))
	for i, k := range keys {
		solo[i] = engine.Keystroke{Key: k.Key, T: k.T - keys[0].T}
	}
	return store.Recording{ResultID: uuid.New(), Mode: "solo", Events: solo}
}

func statsOf(keys []engine.Keystroke) engine.Stats {
	state := engine.NewState(foxText.Body)
	for _, k := range keys {
		state = engine.Apply(state, k)
	}
	return engine.ComputeStats(state)
}

func storeWithGhosts(recordings ...store.Recording) *fakeStore {
	return &fakeStore{texts: []store.Text{foxText, dogText}, recordings: recordings}
}

func startGhostCountdown(t *testing.T, cfg game.Config, st *fakeStore) (*game.Room, *fakeClient, *racepb.Countdown) {
	t.Helper()
	room := startRoom(t, cfg, st)
	annClient := join(t, room, ann)
	annClient.take()
	room.Ready(annClient, true)
	messages := annClient.take()
	if len(messages) != 2 || messages[0].GetCountdown() == nil {
		t.Fatalf("Ann received %v, want a Countdown and a RoomState", messages)
	}
	return room, annClient, messages[0].GetCountdown()
}

func startGhostRace(t *testing.T, st *fakeStore) (*game.Room, *fakeClient, *racepb.Countdown) {
	t.Helper()
	cfg := game.DefaultConfig()
	room, annClient, countdown := startGhostCountdown(t, cfg, st)
	synctest.Sleep(cfg.Countdown)
	annClient.expect(t, "racing host=Ann members=Ann")
	return room, annClient, countdown
}

func onlyGhost(t *testing.T, countdown *racepb.Countdown) *racepb.Member {
	t.Helper()
	if len(countdown.GetGhosts()) != 1 {
		t.Fatalf("ghosts %v, want one", countdown.GetGhosts())
	}
	return countdown.GetGhosts()[0]
}

func TestGhostsFillTheRace(t *testing.T) {
	tests := map[string]struct {
		people, ghosts int
		withGhosts     bool
	}{
		"one person":          {1, 3, true},
		"three people":        {3, 1, true},
		"four people":         {4, 0, true},
		"five people":         {5, 0, true},
		"ghosts switched off": {1, 0, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				st := storeWithGhosts()
				for range 5 {
					st.recordings = append(st.recordings, recordedRace(typed(foxText.Body, 9*second)))
				}
				room := startRoom(t, game.DefaultConfig(), st)
				host := join(t, room, ann)
				want := []string{ann.PlayerID.String()}
				for range test.people - 1 {
					guest := game.Member{PlayerID: uuid.New(), Nickname: "Guest"}
					join(t, room, guest)
					want = append(want, guest.PlayerID.String())
				}
				host.take()
				room.Ready(host, test.withGhosts)
				messages := host.take()
				countdown, state := messages[0].GetCountdown(), messages[1].GetRoomState()

				for _, g := range countdown.GetGhosts() {
					want = append(want, g.GetPlayerId())
				}
				if got := countdown.GetParticipantIds(); len(countdown.GetGhosts()) != test.ghosts || !reflect.DeepEqual(got, want) {
					t.Errorf("%d ghosts in race %v, want %d after the %d people", len(countdown.GetGhosts()), got, test.ghosts, test.people)
				}
				if len(state.GetMembers()) != test.people {
					t.Errorf("the room has %d members, want only the %d people", len(state.GetMembers()), test.people)
				}
			})
		})
	}
}

func TestAGhostTypesAtItsRecordedTimes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, annClient, _ := startGhostRace(t, storeWithGhosts(recordedRace(typed(foxText.Body, 19*1001))))
		synctest.Sleep(time.Second)
		annClient.expect(t)
		synctest.Sleep(100 * time.Millisecond)
		annClient.expect(t, "progress Ann=0 ghost=1")
		synctest.Sleep(900 * time.Millisecond)
		annClient.expect(t)
		synctest.Sleep(100 * time.Millisecond)
		annClient.expect(t, "progress Ann=0 ghost=2")
	})
}

func TestASoloGhostReactsLate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recording := recordedSolo(typed(foxText.Body, 19*second))
		room, annClient, countdown := startGhostRace(t, storeWithGhosts(recording))
		synctest.Sleep(599 * time.Millisecond)
		annClient.expect(t)
		synctest.Sleep(time.Millisecond)
		annClient.expect(t, "progress Ann=0 ghost=1")

		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9*second), time.Now().Add(8400*time.Millisecond), 0)
		annClient.expect(t, "Ann finished in 9000ms", "results Ann=1 Ghost · 12 WPM=2", "finished host=Ann members=Ann")
		if g := onlyGhost(t, countdown); g.GetNickname() != "Ghost · 12 WPM" || g.GetGhostWpm() != 12 {
			t.Errorf("the ghost is %v, want 12 WPM: 19 characters in 18.6 seconds", g)
		}
		if recording.Events[0].T != 0 {
			t.Errorf("the recording's first key moved to %dms, want it unchanged", recording.Events[0].T)
		}
	})
}

func TestTheRaceEndsWithTheLastPerson(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recording := recordedRace(typed(foxText.Body, 60*second))
		st := storeWithGhosts(recording)
		room, annClient, countdown := startGhostRace(t, st)
		start := time.Now()
		synctest.Sleep(3 * time.Second)
		annClient.take()

		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 3*second), time.Now(), 0)
		got := annClient.take()
		if len(got) != 3 || describe(got[0]) != "Ann finished in 3000ms" || describe(got[2]) != "finished host=Ann members=Ann" {
			t.Fatalf("Ann received %v, want her finish, the results and the finished RoomState", got)
		}
		placings := got[1].GetRaceResults().GetPlacings()
		if len(placings) != 2 || placings[0].GetNickname() != "Ann" || placings[0].GetGhost() {
			t.Fatalf("placings %v, want Ann first, not marked as a ghost", placings)
		}
		last, ghost := placings[1], onlyGhost(t, countdown)
		if !last.GetGhost() || last.GetPlayerId() != ghost.GetPlayerId() || last.GetNickname() != ghost.GetNickname() ||
			last.GetPosition() != 2 || last.GetDurationMs() != 60_000 || last.GetDidNotFinish() ||
			math.Round(last.GetWpm()) != float64(ghost.GetGhostWpm()) {
			t.Errorf("second place %v, want %v after its recorded 60 seconds", last, ghost)
		}

		want := []store.NewRaceParticipant{
			{PlayerID: ann.PlayerID, Position: 1, Stats: statsOf(typed(foxText.Body, 3*second)), Events: typed(foxText.Body, 3*second)},
			{Ghost: true, GhostResultID: recording.ResultID, Position: 2, Stats: statsOf(recording.Events), Events: recording.Events},
		}
		if len(st.saved) != 1 || !st.saved[0].StartedAt.Equal(start) || !reflect.DeepEqual(st.saved[0].Participants, want) {
			t.Errorf("saved %+v, want one race with %+v", st.saved, want)
		}

		synctest.Sleep(2 * time.Minute)
		annClient.expect(t)
		if len(st.saved) != 1 {
			t.Errorf("saved %d races, want 1", len(st.saved))
		}
	})
}

func TestAFasterGhostWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, _ := startGhostRace(t, storeWithGhosts(recordedRace(typed(foxText.Body, 5*second))))
		synctest.Sleep(4999 * time.Millisecond)
		annClient.take()
		synctest.Sleep(time.Millisecond)
		annClient.expect(t, "ghost finished in 5000ms", "progress Ann=0 ghost=19")
		synctest.Sleep(4 * time.Second)
		annClient.expect(t)

		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9*second), time.Now(), 0)
		annClient.expect(t, "Ann finished in 9000ms", "results Ghost · 46 WPM=1 Ann=2", "finished host=Ann members=Ann")
	})
}

func TestAGhostWinsByLessThanATick(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, _ := startGhostRace(t, storeWithGhosts(recordedRace(typed(foxText.Body, 9040))))
		synctest.Sleep(9050 * time.Millisecond)
		annClient.take()
		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9050), time.Now(), 0)
		annClient.expect(t, "Ann finished in 9050ms", "results Ghost · 25 WPM=1 Ann=2", "finished host=Ann members=Ann")
	})
}

func TestASlowServerDoesNotDisqualifyAGhost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		cfg.ProgressInterval = 10 * time.Second
		_, annClient, _ := startGhostCountdown(t, cfg, storeWithGhosts(recordedRace(typed(foxText.Body, 3*second))))
		synctest.Sleep(cfg.Countdown)
		annClient.take()
		synctest.Sleep(cfg.ProgressInterval)
		annClient.expect(t, "ghost finished in 3000ms", "progress Ann=0 ghost=19")
	})
}

func TestAGhostMayStopTyping(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		keys := typed("the", 1000)
		for _, k := range typed(foxText.Body[3:], 5000) {
			keys = append(keys, engine.Keystroke{Key: k.Key, T: 40_000 + k.T})
		}
		room, annClient, _ := startGhostRace(t, storeWithGhosts(recordedRace(keys)))
		for i := range 2 {
			synctest.Sleep(20 * time.Second)
			room.Keystrokes(annClient, annClient.race(), []engine.Keystroke{{Key: "x", T: 20_000 * int64(i+1)}}, time.Now(), 0)
		}
		synctest.Sleep(5 * time.Second)

		finished := slices.ContainsFunc(annClient.take(), func(m *racepb.ServerMessage) bool {
			return describe(m) == "ghost finished in 45000ms"
		})
		if !finished {
			t.Error("a ghost that paused for 39 seconds didn't finish")
		}
	})
}

func TestARaceWithNoPeopleLeftEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := storeWithGhosts(recordedRace(typed(foxText.Body, 60*second)))
		room, annClient, _ := startGhostRace(t, st)
		synctest.Sleep(2 * time.Second)
		room.Leave(annClient)
		synctest.Sleep(2 * time.Minute)

		if len(st.saved) != 1 {
			t.Fatalf("saved %d races, want 1", len(st.saved))
		}
		if got := st.saved[0].FinishedAt.Sub(st.saved[0].StartedAt); got != 2*time.Second {
			t.Errorf("the race ended after %v, want 2s: when Ann left", got)
		}
		if p := st.saved[0].Participants; len(p) != 2 || !p[0].Ghost || p[0].Position != 1 || p[1].PlayerID != ann.PlayerID || p[1].Position != 0 {
			t.Errorf("participants %+v, want the ghost first and Ann unfinished", p)
		}
	})
}

func TestGhostsAloneDoNotStartARace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := storeWithGhosts(recordedRace(typed(foxText.Body, 9*second)))
		room, annClient, _ := startGhostCountdown(t, game.DefaultConfig(), st)
		bobClient := join(t, room, bob)
		room.Leave(annClient)
		bobClient.take()
		synctest.Sleep(game.DefaultConfig().Countdown)
		bobClient.expect(t, "waiting host=Bob members=Bob")
		if len(st.saved) != 0 {
			t.Errorf("saved %v, want nothing", st.saved)
		}
	})
}

func TestGhostsAreAnonymous(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recording := recordedRace(typed(foxText.Body, 5*second))
		st := storeWithGhosts(recording)
		st.setTexts(foxText)
		room := startRoom(t, game.DefaultConfig(), st)
		annClient := join(t, room, ann)
		ids := make(map[string]bool)
		for range 2 {
			room.Ready(annClient, true)
			synctest.Sleep(game.DefaultConfig().Countdown + 9*time.Second)
			room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9*second), time.Now(), 0)
			for _, m := range annClient.take() {
				if strings.Contains(m.String(), recording.ResultID.String()) {
					t.Errorf("Ann was sent the recording's ID: %v", m)
				}
				for _, g := range m.GetCountdown().GetGhosts() {
					ids[g.GetPlayerId()] = true
				}
			}
		}
		if len(ids) != 2 || len(st.saved) != 2 {
			t.Errorf("%d ghost IDs in %d races, want a new one in each of 2", len(ids), len(st.saved))
		}
	})
}

func TestGhostsMatchTheRoomsSkill(t *testing.T) {
	tests := map[string]struct {
		averages map[uuid.UUID]float64
		want     float64
	}{
		"the mean of everyone":     {map[uuid.UUID]float64{ann.PlayerID: 40, bob.PlayerID: 80, cat.PlayerID: 200}, 60},
		"a newcomer counts as 50":  {map[uuid.UUID]float64{ann.PlayerID: 80}, 65},
		"a room full of newcomers": {nil, 50},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				st := storeWithGhosts(recordedRace(typed(foxText.Body, 9*second)))
				st.averages = test.averages
				room := startRoom(t, game.DefaultConfig(), st)
				annClient := join(t, room, ann)
				bobClient := join(t, room, bob)
				room.Ready(annClient, true)
				synctest.Sleep(game.DefaultConfig().Countdown)
				room.Leave(bobClient)
				room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9*second), time.Now().Add(9*time.Second), 0)
				join(t, room, bob)
				room.Ready(annClient, true)
				synctest.Wait()

				query := store.RecordingQuery{TargetWPM: test.want, Count: 2, ExcludePlayers: []uuid.UUID{ann.PlayerID, bob.PlayerID}}
				rematch := query
				rematch.ExcludeText = foxText.ID
				if want := []store.RecordingQuery{query, rematch}; !reflect.DeepEqual(st.queries, want) {
					t.Errorf("asked for:\n got %+v\nwant %+v", st.queries, want)
				}
			})
		})
	}
}

func TestARaceWithoutGhostsAfterAll(t *testing.T) {
	unfinished := typed(foxText.Body, 9*second)[:10]
	tests := map[string]func(st *fakeStore){
		"no recordings":                   func(st *fakeStore) { st.recordings = nil },
		"the recordings can't be read":    func(st *fakeStore) { st.pickErr = errors.New("database down") },
		"the averages can't be read":      func(st *fakeStore) { st.averageErr = errors.New("database down") },
		"a recording that doesn't finish": func(st *fakeStore) { st.recordings = []store.Recording{recordedRace(unfinished)} },
		"a recording past the time limit": func(st *fakeStore) { st.recordings = []store.Recording{recordedSolo(typed(foxText.Body, 633*second))} },
		"a recording faster than anyone can type": func(st *fakeStore) {
			st.recordings = []store.Recording{recordedRace(typed(foxText.Body, 600))}
		},
	}
	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				st := storeWithGhosts(recordedRace(typed(foxText.Body, 9*second)))
				breakIt(st)
				room, annClient, countdown := startGhostRace(t, st)
				if len(countdown.GetGhosts()) != 0 || len(countdown.GetParticipantIds()) != 1 || countdown.GetText() != foxText.Body {
					t.Errorf("countdown %v, want only Ann on the fox text", countdown)
				}
				room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9*second), time.Now().Add(9*time.Second), 0)
				annClient.expect(t, "Ann finished in 9000ms", "results Ann=1", "finished host=Ann members=Ann")
			})
		})
	}
}
