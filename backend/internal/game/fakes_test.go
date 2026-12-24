package game_test

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const roomCode = "K7M2QX"

var (
	ann = game.Member{PlayerID: uuid.New(), Nickname: "Ann"}
	bob = game.Member{PlayerID: uuid.New(), Nickname: "Bob"}
	cat = game.Member{PlayerID: uuid.New(), Nickname: "Cat"}
	dan = game.Member{PlayerID: uuid.New(), Nickname: "Dan"}
)

var nicknames = map[string]string{
	ann.PlayerID.String(): "Ann",
	bob.PlayerID.String(): "Bob",
	cat.PlayerID.String(): "Cat",
	dan.PlayerID.String(): "Dan",
}

var (
	foxText = store.Text{ID: "fox", Body: "the quick brown fox"}
	dogText = store.Text{ID: "dog", Body: "jumps over the lazy dog"}
)

type fakeStore struct {
	mu         sync.Mutex
	texts      []store.Text
	recordings []store.Recording
	averages   map[uuid.UUID]float64
	averageErr error
	pickErr    error
	saveErr    error
	bug        bool
	queries    []store.RecordingQuery
	saved      []store.NewRace
	outcomes   map[uuid.UUID]store.RaceOutcome
	outcomeErr error
}

func (s *fakeStore) setTexts(texts ...store.Text) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.texts = texts
}

func (s *fakeStore) setBug(bug bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bug = bug
}

func (s *fakeStore) RandomText(_ context.Context, excludeID string) (store.Text, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bug {
		panic("a bug in this room")
	}
	if len(s.texts) == 0 {
		return store.Text{}, store.ErrNotFound
	}
	for _, text := range s.texts {
		if text.ID != excludeID {
			return text, nil
		}
	}
	return s.texts[0], nil
}

func (s *fakeStore) PickRecordings(ctx context.Context, q store.RecordingQuery) (store.Text, []store.Recording, error) {
	s.queries = append(s.queries, q)
	if s.pickErr != nil {
		return store.Text{}, nil, s.pickErr
	}
	text, err := s.RandomText(ctx, q.ExcludeText)
	return text, s.recordings[:min(q.Count, len(s.recordings))], err
}

func (s *fakeStore) AverageWPM(_ context.Context, players []uuid.UUID) (map[uuid.UUID]float64, error) {
	found := make(map[uuid.UUID]float64)
	for _, id := range players {
		if wpm, ok := s.averages[id]; ok {
			found[id] = wpm
		}
	}
	return found, s.averageErr
}

func (s *fakeStore) SaveRace(_ context.Context, r store.NewRace) error {
	s.saved = append(s.saved, r)
	return s.saveErr
}

func (s *fakeStore) RaceOutcomes(context.Context, uuid.UUID) (map[uuid.UUID]store.RaceOutcome, error) {
	if s.outcomeErr != nil {
		return nil, s.outcomeErr
	}
	return s.outcomes, nil
}

type fakeClient struct {
	mu       sync.Mutex
	messages []*racepb.ServerMessage
	current  *racepb.Countdown
	kicked   bool
}

func (c *fakeClient) Send(m *racepb.ServerMessage) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = append(c.messages, m)
	if race := cmp.Or(m.GetCountdown(), m.GetRaceResumed().GetRace()); race != nil {
		c.current = race
	}
}

func (c *fakeClient) Kick(m *racepb.ServerMessage) {
	c.Send(m)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.kicked = true
}

func (c *fakeClient) wasKicked() bool {
	synctest.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.kicked
}

func (c *fakeClient) race() string {
	synctest.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current.GetRaceId()
}

func (c *fakeClient) raceStart() time.Time {
	synctest.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.UnixMilli(c.current.GetStartAt())
}

func (c *fakeClient) take() []*racepb.ServerMessage {
	synctest.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	messages := c.messages
	c.messages = nil
	return messages
}

func (c *fakeClient) expect(t *testing.T, want ...string) {
	t.Helper()
	var got []string
	for _, m := range c.take() {
		got = append(got, describe(m))
	}
	if !slices.Equal(got, want) {
		t.Errorf("messages:\n got %q\nwant %q", got, want)
	}
}

func racerName(playerID string) string {
	return cmp.Or(nicknames[playerID], "ghost")
}

func describe(m *racepb.ServerMessage) string {
	switch {
	case m.GetRoomState() != nil:
		state := m.GetRoomState()
		host := "nobody"
		names := make([]string, len(state.GetMembers()))
		for i, member := range state.GetMembers() {
			names[i] = member.GetNickname()
			if member.GetPlayerId() == state.GetHostPlayerId() {
				host = member.GetNickname()
			}
		}
		phase := strings.ToLower(strings.TrimPrefix(state.GetPhase().String(), "RACE_PHASE_"))
		return fmt.Sprintf("%s host=%s members=%s", phase, host, strings.Join(names, ","))
	case m.GetWelcome() != nil:
		return "welcome " + m.GetWelcome().GetNickname()
	case m.GetPong() != nil:
		return fmt.Sprintf("pong %v", m.GetPong().GetClientTime())
	case m.GetError() != nil:
		return "error " + strings.TrimPrefix(m.GetError().GetCode().String(), "ERROR_CODE_")
	case m.GetCountdown() != nil:
		return "countdown"
	case m.GetRaceResumed() != nil:
		typed := ""
		for _, k := range m.GetRaceResumed().GetKeystrokes() {
			typed += k.GetKey()
		}
		names := make([]string, len(m.GetRaceResumed().GetRacers()))
		for i, racer := range m.GetRaceResumed().GetRacers() {
			names[i] = racer.GetNickname()
		}
		return fmt.Sprintf("resumed %q racers=%s", typed, strings.Join(names, ","))
	case m.GetProgress() != nil:
		line := "progress"
		for _, p := range m.GetProgress().GetPlayers() {
			line += fmt.Sprintf(" %s=%d", racerName(p.GetPlayerId()), p.GetCorrectLength())
		}
		return line
	case m.GetPlayerFinished() != nil:
		finish := m.GetPlayerFinished()
		return fmt.Sprintf("%s finished in %dms", racerName(finish.GetPlayerId()), finish.GetDurationMs())
	case m.GetRaceResults() != nil:
		line := "results"
		for _, p := range m.GetRaceResults().GetPlacings() {
			place := strconv.Itoa(int(p.GetPosition()))
			if p.GetDidNotFinish() {
				place = "dnf"
			}
			line += fmt.Sprintf(" %s=%s", p.GetNickname(), place)
		}
		return line
	default:
		return m.String()
	}
}

func startRoom(t *testing.T, cfg game.Config, st *fakeStore) *game.Room {
	t.Helper()
	return runRoom(t, game.NewRoom(roomCode, ann.PlayerID, st, st, cfg, slog.New(slog.DiscardHandler)))
}

func runRoom(t *testing.T, room *game.Room) *game.Room {
	t.Helper()
	done := make(chan struct{})
	go func() {
		room.Run()
		close(done)
	}()
	t.Cleanup(func() { <-done })
	return room
}

func join(t *testing.T, room *game.Room, m game.Member) *fakeClient {
	t.Helper()
	c := &fakeClient{}
	if err := room.Join(m, c); err != nil {
		t.Fatalf("%s joining: %v", m.Nickname, err)
	}
	t.Cleanup(func() { room.Leave(c) })
	return c
}
