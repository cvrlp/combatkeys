package game_test

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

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
)

var foxText = store.Text{ID: "fox", Body: "the quick brown fox"}

type fakeStore struct {
	texts []store.Text
}

func (s *fakeStore) RandomText(_ context.Context, excludeID string) (store.Text, error) {
	for _, text := range s.texts {
		if text.ID != excludeID {
			return text, nil
		}
	}
	return store.Text{}, store.ErrNotFound
}

type fakeClient struct {
	messages []*racepb.ServerMessage
}

func (c *fakeClient) Send(m *racepb.ServerMessage) {
	c.messages = append(c.messages, m)
}

func (c *fakeClient) take() []*racepb.ServerMessage {
	synctest.Wait()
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
	case m.GetError() != nil:
		return "error " + strings.TrimPrefix(m.GetError().GetCode().String(), "ERROR_CODE_")
	case m.GetCountdown() != nil:
		return "countdown"
	default:
		return m.String()
	}
}

func startRoom(t *testing.T, cfg game.Config, st game.Store) *game.Room {
	t.Helper()
	room := game.NewRoom(roomCode, ann.PlayerID, st, cfg, slog.New(slog.DiscardHandler))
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
