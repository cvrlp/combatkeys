package game

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const storeTimeout = 5 * time.Second

var (
	ErrRoomFull   = errors.New("game: room is full")
	ErrRoomClosed = errors.New("game: room is closed")
)

type Member struct {
	PlayerID uuid.UUID
	Nickname string
}

type Client interface {
	Send(m *racepb.ServerMessage)
}

type Store interface {
	RandomText(ctx context.Context, excludeID string) (store.Text, error)
}

type RoomInfo struct {
	Code       string
	Players    int
	MaxPlayers int
}

type seat struct {
	Member
	client Client
}

type Room struct {
	code    string
	creator uuid.UUID
	store   Store
	cfg     Config
	log     *slog.Logger

	commands chan func()
	closed   chan struct{}

	idle  *time.Timer
	seats []seat
	phase racepb.RacePhase
}

func NewRoom(code string, creator uuid.UUID, st Store, cfg Config, log *slog.Logger) *Room {
	return &Room{
		code:     code,
		creator:  creator,
		store:    st,
		cfg:      cfg,
		log:      log.With("room", code),
		commands: make(chan func()),
		closed:   make(chan struct{}),
		phase:    racepb.RacePhase_RACE_PHASE_WAITING,
	}
}

func (r *Room) Run() {
	defer close(r.closed)
	r.idle = time.NewTimer(r.cfg.IdleTimeout)
	for {
		select {
		case command := <-r.commands:
			command()
		case <-r.idle.C:
			return
		}
	}
}

func (r *Room) Code() string {
	return r.code
}

func (r *Room) Join(m Member, c Client) error {
	reply := make(chan error, 1)
	if !r.do(func() { reply <- r.join(m, c) }) {
		return ErrRoomClosed
	}
	return <-reply
}

func (r *Room) Leave(c Client) {
	r.do(func() { r.leave(c) })
}

func (r *Room) Ready(c Client) {
	r.do(func() { r.ready(c) })
}

func (r *Room) Info() (RoomInfo, error) {
	reply := make(chan RoomInfo, 1)
	if !r.do(func() {
		reply <- RoomInfo{Code: r.code, Players: len(r.seats), MaxPlayers: r.cfg.MaxPlayers}
	}) {
		return RoomInfo{}, ErrRoomClosed
	}
	return <-reply, nil
}

func (r *Room) do(command func()) bool {
	select {
	case r.commands <- command:
		return true
	case <-r.closed:
		return false
	}
}

func (r *Room) join(m Member, c Client) error {
	i := slices.IndexFunc(r.seats, func(s seat) bool { return s.PlayerID == m.PlayerID })
	if i >= 0 {
		r.seats[i].client.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_REPLACED, "this room was opened in another tab"))
		r.seats[i] = seat{Member: m, client: c}
	} else {
		if len(r.seats) >= r.cfg.MaxPlayers {
			return ErrRoomFull
		}
		r.seats = append(r.seats, seat{Member: m, client: c})
	}
	r.idle.Stop()
	r.sendState()
	return nil
}

func (r *Room) leave(c Client) {
	i := r.seatOf(c)
	if i < 0 {
		return
	}
	r.seats = slices.Delete(r.seats, i, i+1)
	if len(r.seats) == 0 {
		r.idle.Reset(r.cfg.IdleTimeout)
		return
	}
	r.sendState()
}

func (r *Room) ready(c Client) {
	i := r.seatOf(c)
	if i < 0 {
		return
	}
	if r.seats[i].PlayerID != r.host() {
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_NOT_HOST, "only the host can start a race"))
		return
	}
	if r.phase != racepb.RacePhase_RACE_PHASE_WAITING {
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_WRONG_PHASE, "a race is already under way"))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	text, err := r.store.RandomText(ctx, "")
	if err != nil {
		r.log.Error("could not pick a text", "err", err)
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_INTERNAL, "could not start the race, try again"))
		return
	}

	participants := make([]string, len(r.seats))
	for i, s := range r.seats {
		participants[i] = s.PlayerID.String()
	}
	r.phase = racepb.RacePhase_RACE_PHASE_COUNTDOWN
	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_Countdown{Countdown: &racepb.Countdown{
		RaceId:         uuid.NewString(),
		StartAt:        time.Now().Add(r.cfg.Countdown).UnixMilli(),
		TextId:         text.ID,
		Text:           text.Body,
		ParticipantIds: participants,
	}}})
	r.sendState()
}

func (r *Room) seatOf(c Client) int {
	return slices.IndexFunc(r.seats, func(s seat) bool { return s.client == c })
}

func (r *Room) host() uuid.UUID {
	if slices.ContainsFunc(r.seats, func(s seat) bool { return s.PlayerID == r.creator }) {
		return r.creator
	}
	return r.seats[0].PlayerID
}

func (r *Room) sendState() {
	members := make([]*racepb.Member, len(r.seats))
	for i, s := range r.seats {
		members[i] = &racepb.Member{PlayerId: s.PlayerID.String(), Nickname: s.Nickname}
	}
	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_RoomState{RoomState: &racepb.RoomState{
		Code:         r.code,
		Phase:        r.phase,
		HostPlayerId: r.host().String(),
		Members:      members,
	}}})
}

func (r *Room) broadcast(m *racepb.ServerMessage) {
	for _, s := range r.seats {
		s.client.Send(m)
	}
}

func errorMessage(code racepb.ErrorCode, text string) *racepb.ServerMessage {
	return &racepb.ServerMessage{Body: &racepb.ServerMessage_Error{Error: &racepb.Error{Code: code, Message: text}}}
}
