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
	Kick(m *racepb.ServerMessage)
}

type Store interface {
	RandomText(ctx context.Context, excludeID string) (store.Text, error)
	PickRecordings(ctx context.Context, q store.RecordingQuery) (store.Text, []store.Recording, error)
	AverageWPM(ctx context.Context, players []uuid.UUID) (map[uuid.UUID]float64, error)
	SaveRace(ctx context.Context, r store.NewRace) error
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
	public  bool
	store   Store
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

func NewPublicRoom(code string, st Store, cfg Config, log *slog.Logger) *Room {
	cfg.MaxPlayers = cfg.RaceSize
	r := NewRoom(code, uuid.Nil, st, cfg, log)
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
	for {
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
			return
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

func (r *Room) Rename(c Client, nickname string) {
	r.do(func() { r.rename(c, nickname) })
}

func (r *Room) Ready(c Client, withGhosts bool) {
	r.do(func() { r.ready(c, withGhosts) })
}

func (r *Room) Keystrokes(c Client, raceID string, batch []engine.Keystroke, arrived time.Time, rtt time.Duration) {
	r.do(func() { r.keystrokes(c, raceID, batch, arrived, rtt) })
}

func (r *Room) Info() (RoomInfo, error) {
	info, ok := ask(r, func() RoomInfo {
		return RoomInfo{Code: r.code, Players: len(r.seats), MaxPlayers: r.cfg.MaxPlayers}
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
	i := slices.IndexFunc(r.seats, func(s seat) bool { return s.PlayerID == m.PlayerID })
	if i >= 0 {
		old := r.seats[i].client
		old.Kick(errorMessage(racepb.ErrorCode_ERROR_CODE_REPLACED, "this room was opened in another tab"))
		r.race.drop(old)
		r.seats[i] = seat{Member: m, client: c}
	} else {
		if !r.hasSpace() {
			return ErrRoomFull
		}
		r.seats = append(r.seats, seat{Member: m, client: c})
	}
	r.idle.Stop()
	r.updateWait()
	r.sendState()
	r.finishIfOver()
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
	}
	r.updateWait()
	r.race.drop(c)
	r.sendState()
	r.finishIfOver()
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
	if r.seats[i].PlayerID.String() != r.host() {
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_NOT_HOST, "only the host can start a race"))
		return
	}
	if r.phase == racepb.RacePhase_RACE_PHASE_COUNTDOWN || r.phase == racepb.RacePhase_RACE_PHASE_RACING {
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

	participants := make([]string, len(r.race.racers))
	for i, p := range r.race.racers {
		participants[i] = p.PlayerID.String()
	}
	members := make([]*racepb.Member, len(rivals))
	for i, g := range rivals {
		members[i] = &racepb.Member{PlayerId: g.PlayerID.String(), Nickname: g.Nickname, GhostWpm: uint32(g.ghost.wpm)}
	}
	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_Countdown{Countdown: &racepb.Countdown{
		RaceId:         r.race.id.String(),
		StartAt:        r.race.startAt.UnixMilli(),
		TextId:         text.ID,
		Text:           text.Body,
		ParticipantIds: participants,
		Ghosts:         members,
	}}})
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
		r.updateWait()
		r.sendState()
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
		p.out = true
		c.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_REJECTED_KEYSTROKES, err.Error()))
	}
	r.announceIfFinished(p)
	r.finishIfOver()
}

func (r *Room) announceIfFinished(p *racer) {
	if !p.state.Finished {
		return
	}
	stats := engine.ComputeStats(p.state)
	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_PlayerFinished{PlayerFinished: &racepb.PlayerFinished{
		RaceId:     r.race.id.String(),
		PlayerId:   p.PlayerID.String(),
		DurationMs: uint32(stats.DurationMs),
		Wpm:        stats.WPM,
		Accuracy:   stats.Accuracy,
	}}})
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
	if progress := r.race.progress(); progress != nil {
		r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_Progress{Progress: progress}})
	}
	for _, p := range r.race.stoppedTyping(r.cfg.TypingTimeout) {
		p.out = true
		p.client.Send(errorMessage(racepb.ErrorCode_ERROR_CODE_STOPPED_TYPING, "you stopped typing for too long"))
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
	for _, g := range r.race.racingGhosts() {
		r.playGhost(g, wholeRecording)
	}
	ranked := r.race.rank()

	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()
	if err := r.store.SaveRace(ctx, r.race.record(r.code, r.kind(), ranked, time.Now())); err != nil {
		r.log.Error("could not save the race", "race", r.race.id, "err", err)
	}
	r.log.Info("race finished", "race", r.race.id, "participants", len(ranked), "finishers", len(r.race.finishers))

	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_RaceResults{RaceResults: r.race.results(ranked)}})
	r.sendState()
}

func (r *Room) seatOf(c Client) int {
	return slices.IndexFunc(r.seats, func(s seat) bool { return s.client == c })
}

func (r *Room) kind() string {
	if r.public {
		return "public"
	}
	return "private"
}

func (r *Room) host() string {
	if r.public {
		return ""
	}
	if slices.ContainsFunc(r.seats, func(s seat) bool { return s.PlayerID == r.creator }) {
		return r.creator.String()
	}
	return r.seats[0].PlayerID.String()
}

func (r *Room) sendState() {
	if len(r.seats) == 0 {
		return
	}
	members := make([]*racepb.Member, len(r.seats))
	for i, s := range r.seats {
		members[i] = &racepb.Member{PlayerId: s.PlayerID.String(), Nickname: s.Nickname}
	}
	startsAt := int64(0)
	if !r.waitUntil.IsZero() {
		startsAt = r.waitUntil.UnixMilli()
	}
	r.broadcast(&racepb.ServerMessage{Body: &racepb.ServerMessage_RoomState{RoomState: &racepb.RoomState{
		Code:         r.code,
		Phase:        r.phase,
		HostPlayerId: r.host(),
		Members:      members,
		StartsAt:     startsAt,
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
