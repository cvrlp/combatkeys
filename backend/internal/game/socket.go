package game

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/time/rate"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
)

var (
	errWriteTimeout = errors.New("a message took too long to send")
	restarting      = websocket.CloseError{Code: websocket.StatusServiceRestart, Reason: "the server is restarting"}
)

type socket struct {
	service *Service
	cfg     Config
	conn    *websocket.Conn
	limiter *rate.Limiter
	out     chan *racepb.ServerMessage
	stop    context.CancelCauseFunc
	rtt     atomic.Int64

	mu     sync.Mutex
	member Member
	room   *Room
}

func (s *Service) Serve(ctx context.Context, conn *websocket.Conn, m Member) {
	ctx, stop := context.WithCancelCause(ctx)
	conn.SetReadLimit(s.cfg.MaxMessageBytes)
	c := &socket{
		service: s,
		cfg:     s.cfg,
		conn:    conn,
		member:  m,
		limiter: rate.NewLimiter(rate.Limit(s.cfg.MessagesPerSecond), s.cfg.MessagesPerSecond),
		out:     make(chan *racepb.ServerMessage, s.cfg.SendBuffer),
		stop:    stop,
	}
	if !s.addSocket(c) {
		_ = conn.Close(restarting.Code, restarting.Reason)
		return
	}
	defer s.removeSocket(c)

	var tasks sync.WaitGroup
	tasks.Go(func() { c.write(ctx) })
	err := c.greet()
	if err == nil {
		tasks.Go(func() { c.keepAlive(ctx) })
		err = c.read()
	}
	stop(err)

	log := s.log.With("player", m.PlayerID)
	if c.room != nil {
		log = log.With("room", c.room.Code())
		c.room.Disconnect(c)
	}
	tasks.Wait()
	log.Info("socket closed", "reason", context.Cause(ctx))
}

func (c *socket) Send(m *racepb.ServerMessage) {
	select {
	case c.out <- m:
	default:
		c.stop(violation("too slow"))
	}
}

func (c *socket) Kick(m *racepb.ServerMessage) {
	c.Send(m)
	c.stop(websocket.CloseError{Code: websocket.StatusNormalClosure, Reason: m.GetError().GetMessage()})
}

func (c *socket) greet() error {
	timeout := time.AfterFunc(c.cfg.HelloTimeout, func() { c.stop(violation("no Hello in time")) })
	defer timeout.Stop()
	m, _, err := c.next()
	if err != nil {
		return err
	}
	if m.GetHello() == nil {
		return violation("the first message must be Hello")
	}
	c.Send(&racepb.ServerMessage{Body: &racepb.ServerMessage_Welcome{Welcome: &racepb.Welcome{
		PlayerId:   c.member.PlayerID.String(),
		Nickname:   c.nickname(),
		ServerTime: time.Now().UnixMilli(),
	}}})
	return nil
}

func (c *socket) read() error {
	for {
		m, arrived, err := c.next()
		if err != nil {
			return err
		}
		if err := c.handle(m, arrived); err != nil {
			return err
		}
	}
}

func (c *socket) next() (*racepb.ClientMessage, time.Time, error) {
	kind, data, err := c.conn.Read(context.Background())
	arrived := time.Now()
	if err != nil {
		return nil, arrived, err
	}
	if !c.limiter.AllowN(arrived, 1) {
		return nil, arrived, violation("too many messages")
	}
	if kind != websocket.MessageBinary {
		return nil, arrived, violation("only binary messages are allowed")
	}
	m, err := decodeClientMessage(data)
	if errors.Is(err, errUnsupportedProtocol) {
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_UNSUPPORTED_PROTOCOL, "reload the page to get the latest version"))
		return nil, arrived, violation("unsupported protocol version")
	}
	if err != nil {
		return nil, arrived, violation("unreadable message")
	}
	return m, arrived, nil
}

func (c *socket) handle(m *racepb.ClientMessage, arrived time.Time) error {
	switch body := m.GetBody().(type) {
	case *racepb.ClientMessage_Hello:
		c.badRequest("already said Hello")
	case *racepb.ClientMessage_Ping:
		c.Send(&racepb.ServerMessage{Body: &racepb.ServerMessage_Pong{Pong: &racepb.Pong{
			ClientTime: body.Ping.GetClientTime(),
			ServerTime: arrived.UnixMilli(),
		}}})
	case *racepb.ClientMessage_JoinRoom:
		c.join(body.JoinRoom.GetCode())
	case *racepb.ClientMessage_Ready:
		c.inRoom(func(r *Room) { r.Ready(c, body.Ready.GetWithGhosts()) })
	case *racepb.ClientMessage_KeystrokeBatch:
		raceID, keys := body.KeystrokeBatch.GetRaceId(), body.KeystrokeBatch.GetKeystrokes()
		if len(keys) > c.cfg.MaxBatchEvents {
			return violation("too many keystrokes in one message")
		}
		c.inRoom(func(r *Room) { r.Keystrokes(c, raceID, toKeystrokes(keys), arrived, time.Duration(c.rtt.Load())) })
	case *racepb.ClientMessage_Leave:
		c.inRoom(c.leave)
	}
	return nil
}

func (c *socket) nickname() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.member.Nickname
}

func (c *socket) rename(nickname string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.member.Nickname = nickname
	if c.room != nil {
		c.room.Rename(c, nickname)
	}
}

func (c *socket) join(code string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.room != nil {
		c.badRequest("already in a room")
		return
	}
	room, err := c.service.join(code, c.member, c)
	switch {
	case errors.Is(err, ErrRoomFull):
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_ROOM_FULL, "this room is full"))
	case err != nil:
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_ROOM_NOT_FOUND, "there's no room with this code"))
	default:
		c.room = room
	}
}

func (c *socket) leave(r *Room) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r.Leave(c)
	c.room = nil
}

func (c *socket) signOut() {
	c.mu.Lock()
	if c.room != nil {
		c.room.Leave(c)
		c.room = nil
	}
	c.mu.Unlock()
	c.Kick(errorMessage(racepb.ErrorCode_ERROR_CODE_SIGNED_OUT, "you were signed out"))
}

func (c *socket) inRoom(act func(r *Room)) {
	if c.room == nil {
		c.badRequest("join a room first")
		return
	}
	act(c.room)
}

func (c *socket) badRequest(text string) {
	c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_BAD_REQUEST, text))
}

func (c *socket) keepAlive(ctx context.Context) {
	ticks := time.NewTicker(c.cfg.KeepaliveInterval)
	defer ticks.Stop()
	for {
		sent := time.Now()
		pingCtx, cancel := context.WithTimeout(context.Background(), c.cfg.KeepaliveInterval)
		err := c.conn.Ping(pingCtx)
		cancel()
		if err != nil {
			c.stop(fmt.Errorf("no reply to a ping: %w", err))
			return
		}
		c.rtt.Store(int64(min(time.Since(sent), c.cfg.MaxRTT)))
		select {
		case <-ticks.C:
		case <-ctx.Done():
			return
		}
	}
}

func (c *socket) write(ctx context.Context) {
	for ctx.Err() == nil {
		select {
		case m := <-c.out:
			c.writeMessage(m)
		case <-ctx.Done():
		}
	}
	for len(c.out) > 0 {
		c.writeMessage(<-c.out)
	}
	why, ok := errors.AsType[websocket.CloseError](context.Cause(ctx))
	if !ok {
		why = websocket.CloseError{Code: websocket.StatusGoingAway}
	}
	_ = c.conn.Close(why.Code, why.Reason)
}

func (c *socket) writeMessage(m *racepb.ServerMessage) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	timeout := time.AfterFunc(c.cfg.WriteTimeout, func() {
		c.stop(errWriteTimeout)
		cancel()
	})
	defer timeout.Stop()

	data, err := encodeServerMessage(m)
	if err == nil {
		err = c.conn.Write(ctx, websocket.MessageBinary, data)
	}
	if err != nil {
		c.stop(err)
	}
}

func toKeystrokes(keys []*racepb.Keystroke) []engine.Keystroke {
	batch := make([]engine.Keystroke, len(keys))
	for i, k := range keys {
		batch[i] = engine.Keystroke{Key: k.GetKey(), T: int64(k.GetT())}
	}
	return batch
}

func violation(reason string) error {
	return websocket.CloseError{Code: websocket.StatusPolicyViolation, Reason: reason}
}
