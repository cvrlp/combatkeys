package game_test

import (
	"errors"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func typed(text string, lastMs int64) []engine.Keystroke {
	keys := make([]engine.Keystroke, len(text))
	for i := range text {
		keys[i] = engine.Keystroke{Key: text[i : i+1], T: lastMs * int64(i+1) / int64(len(text))}
	}
	return keys
}

func startCountdown(t *testing.T, st *fakeStore) (*game.Room, *fakeClient, *fakeClient) {
	t.Helper()
	room := startRoom(t, game.DefaultConfig(), st)
	annClient := join(t, room, ann)
	bobClient := join(t, room, bob)
	room.Ready(annClient, false)
	annClient.take()
	bobClient.take()
	return room, annClient, bobClient
}

func startRace(t *testing.T, st *fakeStore) (*game.Room, *fakeClient, *fakeClient) {
	t.Helper()
	room, annClient, bobClient := startCountdown(t, st)
	synctest.Sleep(game.DefaultConfig().Countdown)
	annClient.expect(t, "racing host=Ann members=Ann,Bob")
	bobClient.expect(t, "racing host=Ann members=Ann,Bob")
	return room, annClient, bobClient
}

func TestRaceStartsAtTheStartTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, annClient, bobClient := startCountdown(t, &fakeStore{texts: []store.Text{foxText}})

		synctest.Sleep(game.DefaultConfig().Countdown - time.Nanosecond)
		annClient.expect(t)
		synctest.Sleep(time.Nanosecond)
		annClient.expect(t, "racing host=Ann members=Ann,Bob")
		bobClient.expect(t, "racing host=Ann members=Ann,Bob")
	})
}

func TestRaceIsCancelledIfEveryRacerLeavesFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}}
		room, annClient, bobClient := startCountdown(t, st)
		room.Leave(annClient)
		room.Leave(bobClient)
		synctest.Sleep(game.DefaultConfig().Countdown)

		catClient := join(t, room, cat)
		catClient.expect(t, "waiting host=Cat members=Cat")

		room.Ready(catClient, false)
		watcher := join(t, room, bob)
		room.Leave(catClient)
		watcher.take()
		synctest.Sleep(game.DefaultConfig().Countdown)
		watcher.expect(t, "waiting host=Bob members=Bob")

		if len(st.saved) != 0 {
			t.Errorf("saved %v, want nothing from races that never started", st.saved)
		}
	})
}

func TestProgressIsSentWhenItChanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})

		synctest.Sleep(1050 * time.Millisecond)
		annClient.expect(t)
		room.Keystrokes(annClient, annClient.race(), typed("the", 1000), time.Now(), 0)
		annClient.expect(t)
		synctest.Sleep(50 * time.Millisecond)
		annClient.expect(t, "progress Ann=3 Bob=0")
		bobClient.expect(t, "progress Ann=3 Bob=0")

		room.Keystrokes(annClient, annClient.race(), []engine.Keystroke{{Key: "x", T: 1100}}, time.Now(), 0)
		synctest.Sleep(time.Second)
		annClient.expect(t)
	})
}

func TestFinishersAreRankedByFinishTime(t *testing.T) {
	tests := map[string]struct {
		bobMs, annMs int64
		want         []string
	}{
		"the faster finish arrives second": {9500, 9000, []string{
			"Bob finished in 9500ms", "progress Ann=0 Bob=19",
			"Ann finished in 9000ms", "results Ann=1 Bob=2", "finished host=Ann members=Ann,Bob",
		}},
		"a tie goes to the first to arrive": {9000, 9000, []string{
			"Bob finished in 9000ms", "progress Ann=0 Bob=19",
			"Ann finished in 9000ms", "results Bob=1 Ann=2", "finished host=Ann members=Ann,Bob",
		}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
				synctest.Sleep(9550 * time.Millisecond)
				room.Keystrokes(bobClient, bobClient.race(), typed(foxText.Body, test.bobMs), time.Now(), 0)
				synctest.Sleep(100 * time.Millisecond)
				room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, test.annMs), time.Now(), 0)
				annClient.expect(t, test.want...)
				bobClient.expect(t, test.want...)

				synctest.Sleep(game.DefaultConfig().MaxRaceDuration)
				annClient.expect(t)
			})
		})
	}
}

func TestTheRaceIsSavedAndSent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}}
		room, annClient, bobClient := startRace(t, st)
		start := time.Now()
		keys := append([]engine.Keystroke{{Key: "x", T: 100}, {Key: engine.Backspace, T: 200}}, typed(foxText.Body, 9000)...)
		stats := statsOf(keys)

		synctest.Sleep(9050 * time.Millisecond)
		room.Keystrokes(annClient, annClient.race(), keys[:5], time.Now(), 0)
		room.Keystrokes(annClient, annClient.race(), keys[5:], time.Now(), 0)
		room.Leave(bobClient)
		got := annClient.take()

		if len(st.saved) != 1 {
			t.Fatalf("saved %d races, want 1", len(st.saved))
		}
		saved := st.saved[0]
		want := store.NewRace{
			ID:           saved.ID,
			RoomCode:     roomCode,
			Kind:         "private",
			TextID:       foxText.ID,
			RulesVersion: engine.RulesVersion,
			StartedAt:    start,
			FinishedAt:   time.Now(),
			Participants: []store.NewRaceParticipant{
				{PlayerID: ann.PlayerID, Position: 1, Stats: stats, Events: keys},
				{PlayerID: bob.PlayerID},
			},
		}
		if !reflect.DeepEqual(saved, want) {
			t.Errorf("saved:\n got %+v\nwant %+v", saved, want)
		}

		finished := &racepb.PlayerFinished{
			RaceId:     saved.ID.String(),
			PlayerId:   ann.PlayerID.String(),
			DurationMs: 9000,
			Wpm:        stats.WPM,
			Accuracy:   stats.Accuracy,
		}
		results := &racepb.RaceResults{RaceId: saved.ID.String(), Placings: []*racepb.Placing{
			{PlayerId: ann.PlayerID.String(), Nickname: "Ann", Position: 1, DurationMs: 9000, Wpm: stats.WPM, Accuracy: stats.Accuracy},
			{PlayerId: bob.PlayerID.String(), Nickname: "Bob", DidNotFinish: true},
		}}
		if len(got) != 4 || !proto.Equal(got[0].GetPlayerFinished(), finished) || !proto.Equal(got[2].GetRaceResults(), results) {
			t.Errorf("Ann received:\n got %v\nwant %v, the RoomState without Bob, %v and the finished RoomState", got, finished, results)
		}
	})
}

func TestAFailedSaveStillSendsTheResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}, saveErr: errors.New("database down")}
		room, annClient, bobClient := startRace(t, st)
		room.Leave(bobClient)
		annClient.take()
		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9000), time.Now().Add(9*time.Second), 0)
		annClient.expect(t, "Ann finished in 9000ms", "results Ann=1 Bob=dnf", "finished host=Ann members=Ann")
	})
}

func TestTheRefereeChecksKeystrokes(t *testing.T) {
	type batch struct {
		keys    []engine.Keystroke
		arrived time.Duration
	}
	const rtt = 100 * time.Millisecond
	one := func(key string, ms int64) []engine.Keystroke { return []engine.Keystroke{{Key: key, T: ms}} }
	fox := func(ms int64) []engine.Keystroke { return typed(foxText.Body, ms) }

	tests := map[string]struct {
		batches  []batch
		rejected bool
	}{
		"the first key, from a clock slightly ahead": {[]batch{{one("t", 0), -300 * time.Millisecond}}, false},
		"a key as late as a clock error allows":      {[]batch{{one("t", 1300), time.Second}}, false},
		"a key later than its arrival":               {[]batch{{one("t", 1301), time.Second}}, true},
		"a later key in the batch is too late":       {[]batch{{append(one("t", 900), one("h", 1301)...), time.Second}}, true},
		"a finish held up by the network":            {[]batch{{fox(9000), 11100 * time.Millisecond}}, false},
		"a finish that should have arrived sooner":   {[]batch{{fox(9000), 11101 * time.Millisecond}}, true},
		"time going backwards between batches":       {[]batch{{one("t", 500), time.Second}, {one("h", 499), time.Second}}, true},
		"time going backwards within a batch":        {[]batch{{append(one("t", 500), one("h", 499)...), time.Second}}, true},
		"not a key":                                  {[]batch{{one("Enter", 500), time.Second}}, true},
		"faster than anyone can type":                {[]batch{{fox(600), time.Second}}, true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
				start := time.Now()
				var last *racepb.ServerMessage
				for _, b := range test.batches {
					room.Keystrokes(annClient, annClient.race(), b.keys, start.Add(b.arrived), rtt)
					for _, m := range annClient.take() {
						last = m
					}
				}
				if rejected := last.GetError().GetCode() == racepb.ErrorCode_ERROR_CODE_REJECTED_KEYSTROKES; rejected != test.rejected {
					t.Fatalf("rejected = %v, want %v (last message: %v)", rejected, test.rejected, last)
				}
				if !test.rejected {
					return
				}

				bobClient.expect(t)
				room.Keystrokes(annClient, annClient.race(), fox(9000), start.Add(9*time.Second), rtt)
				annClient.expect(t)
				room.Keystrokes(bobClient, bobClient.race(), fox(9500), start.Add(9500*time.Millisecond), rtt)
				bobClient.expect(t, "Bob finished in 9500ms", "results Bob=1 Ann=dnf", "finished host=Ann members=Ann,Bob")
			})
		})
	}
}

func TestKeysAfterTheFinishAreIgnored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}}
		room, annClient, bobClient := startRace(t, st)
		arrived := time.Now().Add(9 * time.Second)
		extra := []engine.Keystroke{{Key: "x", T: 9000}}
		room.Keystrokes(annClient, annClient.race(), append(typed(foxText.Body, 9000), extra...), arrived, 0)
		room.Keystrokes(annClient, annClient.race(), extra, arrived, 0)
		annClient.expect(t, "Ann finished in 9000ms")

		room.Leave(bobClient)
		annClient.expect(t, "racing host=Ann members=Ann", "results Ann=1 Bob=dnf", "finished host=Ann members=Ann")
		if events := st.saved[0].Participants[0].Events; len(events) != len(foxText.Body) {
			t.Errorf("saved %d keystrokes, want the %d up to the finish", len(events), len(foxText.Body))
		}
	})
}

func TestLeavingMidRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
		catClient := join(t, room, cat)
		bobClient.take()
		catClient.take()

		room.Leave(annClient)
		bobClient.expect(t, "racing host=Bob members=Bob,Cat")
		room.Keystrokes(bobClient, bobClient.race(), typed(foxText.Body, 9000), time.Now().Add(9*time.Second), 0)
		bobClient.expect(t, "Bob finished in 9000ms", "results Bob=1 Ann=dnf", "finished host=Bob members=Bob,Cat")
		catClient.take()

		room.Ready(bobClient, false)
		synctest.Sleep(game.DefaultConfig().Countdown)
		room.Keystrokes(bobClient, bobClient.race(), typed(foxText.Body, 9000), time.Now().Add(9*time.Second), 0)
		room.Leave(bobClient)
		catClient.take()
		room.Keystrokes(catClient, catClient.race(), typed(foxText.Body, 9500), time.Now().Add(9500*time.Millisecond), 0)
		catClient.expect(t, "Cat finished in 9500ms", "results Bob=1 Cat=2", "finished host=Cat members=Cat")
	})
}

func TestARaceKeepsTheNamesItStartedWith(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})

		room.Rename(bobClient, "Bobby")
		annClient.expect(t, "racing host=Ann members=Ann,Bobby")
		room.Keystrokes(bobClient, bobClient.race(), typed(foxText.Body, 9000), time.Now().Add(9*time.Second), 0)
		room.Leave(annClient)
		bobClient.expect(t,
			"racing host=Ann members=Ann,Bobby",
			"Bob finished in 9000ms",
			"racing host=Bobby members=Bobby",
			"results Bob=1 Ann=dnf",
			"finished host=Bobby members=Bobby",
		)
	})
}

func TestTheRaceTimeLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}}
		room, annClient, bobClient := startRace(t, st)
		start := time.Now()
		end := start.Add(game.DefaultConfig().MaxRaceDuration)

		for time.Until(end) > 20*time.Second {
			synctest.Sleep(20 * time.Second)
			wrongKey := []engine.Keystroke{{Key: "x", T: time.Since(start).Milliseconds()}}
			room.Keystrokes(annClient, annClient.race(), wrongKey, time.Now(), 0)
			room.Keystrokes(bobClient, bobClient.race(), wrongKey, time.Now(), 0)
		}
		synctest.Sleep(time.Until(end) - time.Nanosecond)
		annClient.expect(t)
		synctest.Sleep(time.Nanosecond)
		annClient.expect(t, "results Ann=dnf Bob=dnf", "finished host=Ann members=Ann,Bob")
		if len(st.saved) != 1 {
			t.Fatalf("saved %d races, want 1", len(st.saved))
		}

		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9000), start.Add(9*time.Second), 0)
		synctest.Sleep(time.Second)
		annClient.expect(t)
	})
}

func TestSomeoneWhoStopsTypingDidNotFinish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
		synctest.Sleep(time.Second)
		room.Keystrokes(bobClient, bobClient.race(), typed("the", 1000), time.Now(), 0)
		synctest.Sleep(19 * time.Second)
		room.Keystrokes(annClient, annClient.race(), []engine.Keystroke{{Key: "x", T: 20_000}}, time.Now(), 0)
		room.Keystrokes(bobClient, bobClient.race(), nil, time.Now(), 0)
		annClient.take()
		bobClient.take()

		synctest.Sleep(11*time.Second - time.Nanosecond)
		bobClient.expect(t)
		synctest.Sleep(time.Nanosecond)
		bobClient.expect(t, "error STOPPED_TYPING")
		annClient.expect(t)

		synctest.Sleep(9 * time.Second)
		keys := []engine.Keystroke{{Key: engine.Backspace, T: 39_000}}
		for _, k := range typed(foxText.Body, 900) {
			keys = append(keys, engine.Keystroke{Key: k.Key, T: 39_000 + k.T})
		}
		room.Keystrokes(bobClient, bobClient.race(), typed(foxText.Body, 900)[3:], time.Now(), 0)
		room.Keystrokes(annClient, annClient.race(), keys, time.Now(), 0)
		got := annClient.take()
		if len(got) < 2 || describe(got[len(got)-2]) != "results Ann=1 Bob=dnf" {
			t.Errorf("Ann received %v, want results with only Ann finishing", got)
		}
	})
}

func TestAFinisherMayWaitForTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startRace(t, &fakeStore{texts: []store.Text{foxText}})
		synctest.Sleep(9 * time.Second)
		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9000), time.Now(), 0)
		synctest.Sleep(16 * time.Second)
		room.Keystrokes(bobClient, bobClient.race(), typed("the", 25_000), time.Now(), 0)
		synctest.Sleep(time.Second)
		annClient.take()

		synctest.Sleep(20 * time.Second)
		annClient.expect(t)
		room.Leave(bobClient)
		annClient.expect(t, "racing host=Ann members=Ann", "results Ann=1 Bob=dnf", "finished host=Ann members=Ann")
	})
}

func TestARaceNobodyTypesInEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}}
		_, annClient, bobClient := startRace(t, st)

		synctest.Sleep(game.DefaultConfig().TypingTimeout)
		for _, c := range []*fakeClient{annClient, bobClient} {
			c.expect(t, "error STOPPED_TYPING", "results Ann=dnf Bob=dnf", "finished host=Ann members=Ann,Bob")
		}
		if len(st.saved) != 1 {
			t.Errorf("saved %d races, want 1", len(st.saved))
		}
	})
}

func TestKeystrokesFromSomeoneNotRacing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room := startRoom(t, game.DefaultConfig(), &fakeStore{texts: []store.Text{foxText}})
		annClient := join(t, room, ann)
		annClient.take()
		room.Keystrokes(annClient, annClient.race(), typed("the", 0), time.Now(), 0)
		annClient.expect(t, "error NOT_IN_RACE")

		room.Ready(annClient, false)
		synctest.Sleep(game.DefaultConfig().Countdown)
		bobClient := join(t, room, bob)
		bobClient.expect(t, "racing host=Ann members=Ann,Bob")
		room.Keystrokes(bobClient, bobClient.race(), typed("the", 0), time.Now(), 0)
		bobClient.expect(t, "error NOT_IN_RACE")
	})
}

func TestAFinishWhileTheClocksDisagreeEndsTheRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		room, annClient, bobClient := startCountdown(t, &fakeStore{texts: []store.Text{{ID: "go", Body: "go"}}})
		room.Leave(bobClient)
		annClient.take()
		room.Keystrokes(annClient, annClient.race(), typed("go", 100), time.Now().Add(game.DefaultConfig().Countdown-200*time.Millisecond), 0)
		annClient.expect(t, "Ann finished in 100ms")
		synctest.Sleep(game.DefaultConfig().Countdown)
		annClient.expect(t, "racing host=Ann members=Ann", "results Ann=1 Bob=dnf", "finished host=Ann members=Ann")
	})
}

func TestRematch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText, dogText}}
		room, annClient, bobClient := startRace(t, st)
		catClient := join(t, room, cat)
		annClient.take()

		room.Ready(annClient, false)
		annClient.expect(t, "error WRONG_PHASE")
		arrived := time.Now().Add(9 * time.Second)
		room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9000), arrived, 0)
		room.Keystrokes(bobClient, bobClient.race(), typed(foxText.Body, 9000), arrived, 0)
		annClient.take()
		bobClient.take()
		catClient.take()

		room.Ready(annClient, false)
		countdown := annClient.take()[0].GetCountdown()
		if countdown.GetRaceId() == st.saved[0].ID.String() {
			t.Error("the rematch has the same race ID as the first race")
		}
		if countdown.GetTextId() != dogText.ID {
			t.Errorf("the rematch uses text %q, want the one that wasn't just raced", countdown.GetTextId())
		}

		synctest.Sleep(game.DefaultConfig().Countdown)
		catClient.expect(t, "countdown", "countdown host=Ann members=Ann,Bob,Cat", "racing host=Ann members=Ann,Bob,Cat")
		arrived = time.Now().Add(9 * time.Second)
		for _, c := range []*fakeClient{catClient, bobClient, annClient} {
			room.Keystrokes(c, c.race(), typed(dogText.Body, 9000), arrived, 0)
		}
		catClient.expect(t, "Cat finished in 9000ms", "Bob finished in 9000ms", "Ann finished in 9000ms",
			"results Cat=1 Bob=2 Ann=3", "finished host=Ann members=Ann,Bob,Cat")
		if len(st.saved) != 2 {
			t.Errorf("saved %d races, want 2", len(st.saved))
		}
	})
}

func TestKeysFromTheLastRaceAreIgnored(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText, dogText}}
		room, annClient, bobClient := startRace(t, st)
		lastRace := annClient.race()
		room.Keystrokes(annClient, lastRace, typed(foxText.Body, 9000), time.Now().Add(9*time.Second), 0)
		room.Keystrokes(bobClient, lastRace, typed(foxText.Body, 9500), time.Now().Add(9500*time.Millisecond), 0)
		room.Ready(annClient, false)
		annClient.take()

		late := []engine.Keystroke{{Key: "x", T: 9600}}
		room.Keystrokes(annClient, lastRace, late, time.Now(), 0)
		annClient.expect(t)
		synctest.Sleep(game.DefaultConfig().Countdown)
		room.Leave(bobClient)
		annClient.take()
		room.Keystrokes(annClient, lastRace, late, time.Now().Add(10*time.Second), 0)
		annClient.expect(t)

		room.Keystrokes(annClient, annClient.race(), typed(dogText.Body, 9000), time.Now().Add(9*time.Second), 0)
		annClient.expect(t, "Ann finished in 9000ms", "results Ann=1 Bob=dnf", "finished host=Ann members=Ann")
	})
}

func ownOutcome(t *testing.T, c *fakeClient) *racepb.RaceOutcome {
	t.Helper()
	for _, m := range c.take() {
		if results := m.GetRaceResults(); results != nil {
			return results.GetMine()
		}
	}
	t.Fatal("no results arrived")
	return nil
}

func TestTheResultsTellEachRacerTheirOwnOutcome(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &fakeStore{texts: []store.Text{foxText}, outcomes: map[uuid.UUID]store.RaceOutcome{
			ann.PlayerID: {
				Rating: &store.RatingChange{Before: 1040.2, After: 1055.7, Races: 12},
				Past:   &store.PastRaces{BestWPM: 80, LastWPM: 70, WeekAccuracy: 0.97},
			},
			bob.PlayerID: {Rating: &store.RatingChange{Before: 1510, After: 1494.5, Races: 10}},
		}}
		room, annClient, bobClient := startRace(t, st)
		time.Sleep(10 * time.Second)
		for _, c := range []*fakeClient{annClient, bobClient} {
			c.take()
			room.Keystrokes(c, c.race(), typed(foxText.Body, 9000), time.Now(), 0)
		}

		goal := func(title racepb.RaceTitle, from, rating int32) *racepb.RaceGoal {
			return &racepb.RaceGoal{Title: title, From: from, Rating: rating}
		}
		want := &racepb.RaceOutcome{
			Before: &racepb.RaceStanding{Races: 11, Rating: 1040, Title: racepb.RaceTitle_RACE_TITLE_TYPIST, Next: goal(racepb.RaceTitle_RACE_TITLE_WORDSMITH, 900, 1050)},
			After:  &racepb.RaceStanding{Races: 12, Rating: 1056, Title: racepb.RaceTitle_RACE_TITLE_WORDSMITH, Next: goal(racepb.RaceTitle_RACE_TITLE_TYPEMASTER, 1050, 1250)},
			Past:   &racepb.PastRaces{BestWpm: 80, LastWpm: 70, WeekAccuracy: 0.97},
		}
		if got := ownOutcome(t, annClient); !proto.Equal(got, want) {
			t.Errorf("Ann's outcome:\n got %v\nwant %v", got, want)
		}
		want = &racepb.RaceOutcome{
			Before: &racepb.RaceStanding{Races: 9},
			After:  &racepb.RaceStanding{Races: 10, Rating: 1495, Title: racepb.RaceTitle_RACE_TITLE_TYPEMASTER, Next: goal(racepb.RaceTitle_RACE_TITLE_GOD_OF_TYPING, 1250, 1500)},
		}
		if got := ownOutcome(t, bobClient); !proto.Equal(got, want) {
			t.Errorf("Bob's outcome, with a rank for the first time:\n got %v\nwant %v", got, want)
		}

		room.Disconnect(annClient)
		if got := ownOutcome(t, join(t, room, ann)); got.GetAfter().GetRating() != 1056 {
			t.Errorf("Ann's outcome after coming back: %v, want the same one", got)
		}
	})
}

func TestResultsWithoutAnOutcome(t *testing.T) {
	for name, st := range map[string]*fakeStore{
		"the race wasn't saved":     {saveErr: errors.New("database down")},
		"the outcome couldn't load": {outcomeErr: errors.New("database down")},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				st.texts = []store.Text{foxText}
				st.outcomes = map[uuid.UUID]store.RaceOutcome{ann.PlayerID: {Past: &store.PastRaces{BestWPM: 80, LastWPM: 80}}}
				room, annClient, bobClient := startRace(t, st)
				room.Leave(bobClient)
				annClient.take()
				room.Keystrokes(annClient, annClient.race(), typed(foxText.Body, 9000), time.Now().Add(9*time.Second), 0)
				if got := ownOutcome(t, annClient); got != nil {
					t.Errorf("outcome %v, want none", got)
				}
			})
		})
	}
}
