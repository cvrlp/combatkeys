package game

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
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
	Title    rating.Title
	Rating   int
	Guest    bool
}

type Client interface {
	Send(m *racepb.ServerMessage)
	Kick(m *racepb.ServerMessage)
}

type Store interface {
	RandomText(ctx context.Context, excludeID string) (store.Text, error)
	PickRecordings(ctx context.Context, q store.RecordingQuery) (store.Text, []store.Recording, error)
	AverageWPM(ctx context.Context, players []uuid.UUID) (map[uuid.UUID]float64, error)
	RaceOutcomes(ctx context.Context, raceID uuid.UUID) (map[uuid.UUID]store.RaceOutcome, error)
}

type Results interface {
	SaveRace(ctx context.Context, r store.NewRace) error
}

type RoomInfo struct {
	Code       string
	Players    int
	MaxPlayers int
	Host       string
}

type seat struct {
	Member
	client Client
}

type Room struct {
	code    string
	creator uuid.UUID
	public  bool
	store   Store
	results Results
	cfg     Config
	log     *slog.Logger

	commands chan func()
	closed   chan struct{}

	idle  *time.Timer
	wait  *time.Timer
	start *time.Timer
	ticks *time.Ticker
	limit *time.Timer

	seats     []seat
	phase     racepb.RacePhase
	waitUntil time.Time
	race      *race
	draining  bool
	stopped   bool
}

func NewRoom(code string, creator uuid.UUID, st Store, res Results, cfg Config, log *slog.Logger) *Room {
	return &Room{
		code:     code,
		creator:  creator,
		store:    st,
		results:  res,
		cfg:      cfg,
		log:      log.With("room", code),
		commands: make(chan func()),
		closed:   make(chan struct{}),
		phase:    racepb.RacePhase_RACE_PHASE_WAITING,
	}
}

func NewPublicRoom(code string, st Store, res Results, cfg Config, log *slog.Logger) *Room {
	cfg.MaxPlayers = cfg.RaceSize
	r := NewRoom(code, uuid.Nil, st, res, cfg, log)
	r.public = true
	return r
}

func (r *Room) Run() {
	defer close(r.closed)
	defer r.containCrash()
	r.idle = time.NewTimer(r.cfg.IdleTimeout)
	r.wait = time.NewTimer(r.cfg.QuickRaceWait)
	r.wait.Stop()
	r.start = time.NewTimer(r.cfg.Countdown)
	r.start.Stop()
	r.ticks = time.NewTicker(r.cfg.ProgressInterval)
	r.ticks.Stop()
	r.limit = time.NewTimer(r.cfg.MaxRaceDuration)
	r.limit.Stop()
	for !r.stopped {
		select {
		case command := <-r.commands:
			command()
		case <-r.wait.C:
			r.startQuickRace()
		case <-r.start.C:
			r.startRace()
		case <-r.ticks.C:
			r.tick()
		case <-r.limit.C:
			r.finishRace()
		case <-r.idle.C:
			r.stopped = true
		}
	}
}

func (r *Room) containCrash() {
	reason := recover()
	if reason == nil {
		return
	}
	r.log.Error("a room crashed", "panic", reason, "stack", string(debug.Stack()))
	for _, s := range r.seats {
		s.client.Kick(errorMessage(racepb.ErrorCode_ERROR_CODE_ROOM_NOT_FOUND, "this room has closed"))
	}
}

func (r *Room) Code() string {
	return r.code
}

func (r *Room) Join(m Member, c Client) error {
	err, ok := ask(r, func() error { return r.join(m, c) })
	if !ok {
		return ErrRoomClosed
	}
	return err
}

func (r *Room) Leave(c Client) {
	r.do(func() { r.leave(c) })
}

func (r *Room) Disconnect(c Client) {
	r.do(func() { r.disconnect(c) })
}

func (r *Room) Rename(c Client, nickname string) {
	r.do(func() { r.rename(c, nickname) })
}

func (r *Room) Ready(c Client, withGhosts bool) {
	r.do(func() { r.ready(c, withGhosts) })
}

func (r *Room) Keystrokes(c Client, raceID string, batch []engine.Keystroke, arrived time.Time, rtt time.Duration) {
	r.do(func() { r.keystrokes(c, raceID, batch, arrived, rtt) })
}

func (r *Room) Drain() {
	r.do(func() {
		r.draining = true
		r.closeIfDrained()
	})
}

func (r *Room) Info() (RoomInfo, error) {
	info, ok := ask(r, func() RoomInfo {
		info := RoomInfo{Code: r.code, Players: len(r.seats), MaxPlayers: r.cfg.MaxPlayers}
		if host := r.host(); host != nil {
			info.Host = host.Nickname
		}
		return info
	})
	if !ok {
		return RoomInfo{}, ErrRoomClosed
	}
	return info, nil
}

func (r *Room) HasSpace() bool {
	free, ok := ask(r, r.hasSpace)
	return ok && free
}

func (r *Room) do(command func()) bool {
	select {
	case r.commands <- command:
		return true
	case <-r.closed:
		return false
	}
}

func ask[T any](r *Room, question func() T) (answer T, ok bool) {
	reply := make(chan T, 1)
	if !r.do(func() { reply <- question() }) {
		return answer, false
	}
	select {
	case answer = <-reply:
		return answer, true
	case <-r.closed:
		return answer, false
	}
}

func (r *Room) join(m Member, c Client) error {
	var racing *racer
	if r.phase != racepb.RacePhase_RACE_PHASE_WAITING {
		racing = r.race.returning(m.PlayerID)
	}
	i := r.seatOfPlayer(m.PlayerID)
	switch {
	case i >= 0:
		r.seats[i].client.Kick(errorMessage(racepb.ErrorCode_ERROR_CODE_REPLACED, "this room was opened in another tab"))
		r.seats[i] = seat{Member: m, client: c}
	case r.hasSpace(), racing != nil && len(r.seats) < r.cfg.MaxPlayers:
		r.seats = append(r.seats, seat{Member: m, client: c})
	default:
		return ErrRoomFull
	}
	r.idle.Stop()
	r.updateWait()
	r.sendState()
	if racing != nil {
		r.resume(racing, c)
	}
	return nil
}

func (r *Room) resume(p *racer, c Client) {
	p.client, p.awaySince = c, time.Time{}
	if r.phase == racepb.RacePhase_RACE_PHASE_FINISHED {
		c.Send(r.race.results(r.race.rank(), p.PlayerID))
	} else {
		c.Send(&racepb.ServerMessage{Body: &racepb.ServerMessage_RaceResumed{RaceResumed: r.race.resumed(p)}})
		for _, f := range r.race.finishers {
			c.Send(&racepb.ServerMessage{Body: &racepb.ServerMessage_PlayerFinished{PlayerFinished: r.race.finish(f)}})
		}
		c.Send(&racepb.ServerMessage{Body: &racepb.ServerMessage_Progress{Progress: r.race.progress()}})
	}
	if p.outReason != nil {
		c.Send(p.outReason)
	}
}

func (r *Room) leave(c Client) {
	i := r.seatOf(c)
	if i < 0 {
		return
	}
	r.race.drop(c)
	r.removeSeat(i)
	r.updateWait()
	r.sendState()
	r.finishIfOver()
}

func (r *Room) disconnect(c Client) {
	i := r.seatOf(c)
	if i < 0 {
		return
	}
	if p := r.race.racerOf(c); p != nil && !p.out && r.raceUnderWay() {
		p.awaySince = time.Now()
		p.client, r.seats[i].client = awayClient{}, awayClient{}
		return
	}
	r.removeSeat(i)
	r.updateWait()
	r.sendState()
}

func (r *Room) removeSeat(i int) {
	r.seats = slices.Delete(r.seats, i, i+1)
	if len(r.seats) == 0 {
		r.idle.Reset(r.cfg.IdleTimeout)
	}
}

func (r *Room) releaseSeats(away []*racer) {
	for _, p := range away {
		p.awaySince = time.Time{}
		r.removeSeat(r.seatOfPlayer(p.PlayerID))
	}
}

func (r *Room) raceUnderWay() bool {
	return r.phase == racepb.RacePhase_RACE_PHASE_COUNTDOWN || r.phase == racepb.RacePhase_RACE_PHASE_RACING
}

func (r *Room) hasSpace() bool {
	open := !r.public || r.phase == racepb.RacePhase_RACE_PHASE_WAITING
	return open && len(r.seats) < r.cfg.MaxPlayers
}

func (r *Room) updateWait() {
	if !r.public || r.phase != racepb.RacePhase_RACE_PHASE_WAITING {
		return
	}
	switch {
	case len(r.seats) == 0:
		r.stopWait()
	case len(r.seats) == r.cfg.MaxPlayers:
		r.startWait(0)
	case r.waitUntil.IsZero():
		r.startWait(r.cfg.QuickRaceWait)
	}
}

func (r *Room) startWait(d time.Duration) {
	r.waitUntil = time.Now().Add(d)
	r.wait.Reset(d)
}

func (r *Room) stopWait() {
	r.waitUntil = time.Time{}
	r.wait.Stop()
}

func (r *Room) startQuickRace() {
	if err := r.startCountdown(r.cfg.RaceSize - len(r.seats)); err != nil {
		r.log.Error("could not pick a text", "err", err)
		r.broadcast(errorMessage(racepb.ErrorCode_ERROR_CODE_INTERNAL, "could not start the race, trying again"))
		r.startWait(r.cfg.QuickRaceWait)
		r.sendState()
	}
}

func (r *Room) rename(c Client, nickname string) {
	i := r.seatOf(c)
	if i < 0 {
		return
	}
	r.seats[i].Nickname = nickname
	r.sendState()
}

func (r *Room) ready(c Client, withGhosts bool) {
	i := r.seatOf(c)
	if i < 0 {
		return
	}
	if host := r.host(); host == nil || host.PlayerID != r.seats[i].PlayerID {
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_NOT_HOST, "only the host can start a race"))
		return
	}
	if r.raceUnderWay() {
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_WRONG_PHASE, "a race is already under way"))
		return
	}

	ghosts := 0
	if withGhosts {
		ghosts = r.cfg.RaceSize - len(r.seats)
	}
	if err := r.startCountdown(ghosts); err != nil {
		r.log.Error("could not pick a text", "err", err)
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_INTERNAL, "could not start the race, try again"))
	}
}

func (r *Room) startCountdown(ghosts int) error {
	text, recordings, err := r.pickText(ghosts)
	if err != nil {
		return err
	}
	var rivals []*racer
	for _, rec := range recordings {
		if g, ok := newGhost(text, rec, r.cfg); ok {
			rivals = append(rivals, g)
		}
	}

	r.race = newRace(text, time.Now().Add(r.cfg.Countdown), r.seats, rivals)
	r.phase = racepb.RacePhase_RACE_PHASE_COUNTDOWN
	r.stopWait()
	r.start.Reset(r.cfg.Countdown)

	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_Countdown{Countdown: r.race.countdown()}})
	r.sendState()
	return nil
}

func (r *Room) pickText(ghosts int) (store.Text, []store.Recording, error) {
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	previous := ""
	if r.race != nil {
		previous = r.race.text.ID
	}
	if ghosts > 0 {
		text, recordings, err := r.pickRecordings(ctx, ghosts, previous)
		if err == nil {
			return text, recordings, nil
		}
		r.log.Error("could not pick ghosts", "err", err)
	}
	text, err := r.store.RandomText(ctx, previous)
	return text, nil, err
}

func (r *Room) pickRecordings(ctx context.Context, count int, previous string) (store.Text, []store.Recording, error) {
	players := make([]uuid.UUID, len(r.seats))
	for i, s := range r.seats {
		players[i] = s.PlayerID
	}
	averages, err := r.store.AverageWPM(ctx, players)
	if err != nil {
		return store.Text{}, nil, err
	}
	total := 0.0
	for _, id := range players {
		wpm, ok := averages[id]
		if !ok {
			wpm = r.cfg.DefaultWPM
		}
		total += wpm
	}
	return r.store.PickRecordings(ctx, store.RecordingQuery{
		TargetWPM:      total / float64(len(players)),
		Count:          count,
		ExcludeText:    previous,
		ExcludePlayers: players,
	})
}

func (r *Room) startRace() {
	if r.race.deserted() {
		r.phase = racepb.RacePhase_RACE_PHASE_WAITING
		r.releaseSeats(r.race.awayFor(0))
		r.sendState()
		r.closeIfDrained()
		return
	}
	r.phase = racepb.RacePhase_RACE_PHASE_RACING
	r.ticks.Reset(r.cfg.ProgressInterval)
	r.limit.Reset(r.cfg.MaxRaceDuration)
	r.log.Info("race started", "race", r.race.id, "participants", len(r.race.racers), "ghosts", len(r.race.racingGhosts()))
	r.sendState()
	r.finishIfOver()
}

func (r *Room) keystrokes(c Client, raceID string, batch []engine.Keystroke, arrived time.Time, rtt time.Duration) {
	p := r.race.racerOf(c)
	if p == nil {
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_NOT_IN_RACE, "you're not in this race"))
		return
	}
	if p.done() || raceID != r.race.id.String() {
		return
	}
	if err := r.race.apply(p, batch, arrived, rtt, r.cfg); err != nil {
		p.disqualify(racepb.ErrorCode_ERROR_CODE_REJECTED_KEYSTROKES, err.Error())
	}
	r.announceIfFinished(p)
	r.finishIfOver()
}

func (r *Room) announceIfFinished(p *racer) {
	if p.state.Finished {
		r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_PlayerFinished{PlayerFinished: r.race.finish(p)}})
	}
}

func (r *Room) playGhost(g *racer, until time.Duration) {
	if err := r.race.play(g, until, r.cfg); err != nil {
		g.out = true
		r.log.Error("a ghost's keystrokes were rejected", "race", r.race.id, "err", err)
	}
}

func (r *Room) tick() {
	for _, g := range r.race.racingGhosts() {
		r.playGhost(g, time.Since(r.race.startAt))
		r.announceIfFinished(g)
	}
	if r.race.moved() {
		r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_Progress{Progress: r.race.progress()}})
	}
	for _, p := range r.race.stoppedTyping(r.cfg.TypingTimeout) {
		p.disqualify(racepb.ErrorCode_ERROR_CODE_STOPPED_TYPING, "you stopped typing for too long")
	}
	if gone := r.race.awayFor(r.cfg.RejoinTime); len(gone) > 0 {
		for _, p := range gone {
			if !p.done() {
				p.disqualify(racepb.ErrorCode_ERROR_CODE_AWAY_TOO_LONG, "you were away for too long")
			}
		}
		r.releaseSeats(gone)
		r.sendState()
	}
	r.finishIfOver()
}

func (r *Room) finishIfOver() {
	if r.phase == racepb.RacePhase_RACE_PHASE_RACING && r.race.over() {
		r.finishRace()
	}
}

func (r *Room) finishRace() {
	r.ticks.Stop()
	r.limit.Stop()
	r.phase = racepb.RacePhase_RACE_PHASE_FINISHED
	r.releaseSeats(r.race.awayFor(0))
	for _, g := range r.race.racingGhosts() {
		r.playGhost(g, wholeRecording)
	}
	ranked := r.race.rank()

	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if err := r.results.SaveRace(ctx, r.race.record(r.code, r.kind(), ranked)); err != nil {
		r.log.Error("could not save the race", "race", r.race.id, "err", err)
	} else if r.race.outcomes, err = r.store.RaceOutcomes(ctx, r.race.id); err != nil {
		r.log.Error("could not load the race's outcomes", "race", r.race.id, "err", err)
	}
	r.log.Info("race finished", "race", r.race.id, "participants", len(ranked), "finishers", len(r.race.finishers))

	for _, s := range r.seats {
		s.client.Send(r.race.results(ranked, s.PlayerID))
	}
	r.sendState()
	r.closeIfDrained()
}

func (r *Room) closeIfDrained() {
	if !r.draining || r.raceUnderWay() {
		return
	}
	for _, s := range r.seats {
		s.client.Kick(errorMessage(racepb.ErrorCode_ERROR_CODE_RESTARTING, "the server is restarting"))
	}
	r.seats = nil
	r.stopped = true
}

func (r *Room) seatOf(c Client) int {
	return slices.IndexFunc(r.seats, func(s seat) bool { return s.client == c })
}

func (r *Room) seatOfPlayer(id uuid.UUID) int {
	return slices.IndexFunc(r.seats, func(s seat) bool { return s.PlayerID == id })
}

func (r *Room) kind() string {
	if r.public {
		return "public"
	}
	return "private"
}

func (r *Room) host() *Member {
	if r.public || len(r.seats) == 0 {
		return nil
	}
	return &r.seats[max(r.seatOfPlayer(r.creator), 0)].Member
}

func (r *Room) sendState() {
	if len(r.seats) == 0 {
		return
	}
	members := make([]*racepb.Member, len(r.seats))
	for i, s := range r.seats {
		members[i] = &racepb.Member{
			PlayerId: s.PlayerID.String(),
			Nickname: s.Nickname,
			Title:    protocolTitles[s.Title],
			Rating:   int32(s.Rating),
			Guest:    s.Guest,
		}
	}
	state := &racepb.RoomState{
		Code:    r.code,
		Phase:   r.phase,
		Members: members,
	}
	if host := r.host(); host != nil {
		state.HostPlayerId = host.PlayerID.String()
	}
	if !r.waitUntil.IsZero() {
		state.StartsAt = r.waitUntil.UnixMilli()
	}
	if r.race != nil {
		state.RaceId = r.race.id.String()
	}
	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_RoomState{RoomState: state}})
}

func (r *Room) broadcast(m *racepb.ServerMessage) {
	for _, s := range r.seats {
		s.client.Send(m)
	}
}

func errorMessage(code racepb.ErrorCode, text string) *racepb.ServerMessage {
	return &racepb.ServerMessage{Body: &racepb.ServerMessage_Error{Error: &racepb.Error{Code: code, Message: text}}}
}
