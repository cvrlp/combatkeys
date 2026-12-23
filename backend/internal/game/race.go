package game

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

var (
	errKeyTooLate     = errors.New("a key was typed later than it arrived")
	errFinishTooEarly = errors.New("the finish arrived too long after it was typed")
)

type racer struct {
	seat
	ghost     *ghost
	state     engine.State
	keys      []engine.Keystroke
	lastKeyAt time.Time
	shown     int
	out       bool
	outReason *racepb.ServerMessage
	left      bool
	awaySince time.Time
	position  int
}

type awayClient struct{}

func (awayClient) Send(*racepb.ServerMessage) {}

func (awayClient) Kick(*racepb.ServerMessage) {}

func (p *racer) done() bool {
	return p.out || p.state.Finished
}

func (p *racer) disqualify(code racepb.ErrorCode, reason string) {
	p.out = true
	p.outReason = errorMessage(code, reason)
	p.client.Send(p.outReason)
}

func (p *racer) away() bool {
	return !p.awaySince.IsZero()
}

func (p *racer) member() *racepb.Member {
	m := &racepb.Member{PlayerId: p.PlayerID.String(), Nickname: p.Nickname}
	if p.ghost != nil {
		m.GhostWpm = uint32(p.ghost.wpm)
	}
	return m
}

type race struct {
	id        uuid.UUID
	text      store.Text
	startAt   time.Time
	racers    []*racer
	finishers []*racer
	outcomes  map[uuid.UUID]store.RaceOutcome
}

func newRace(text store.Text, startAt time.Time, seats []seat, ghosts []*racer) *race {
	racers := make([]*racer, len(seats), len(seats)+len(ghosts))
	for i, s := range seats {
		racers[i] = &racer{seat: s, state: engine.NewState(text.Body), lastKeyAt: startAt}
	}
	racers = append(racers, ghosts...)
	return &race{id: uuid.New(), text: text, startAt: startAt, racers: racers}
}

func (rc *race) racerOf(c Client) *racer {
	if rc == nil {
		return nil
	}
	i := slices.IndexFunc(rc.racers, func(p *racer) bool { return p.client == c })
	if i < 0 {
		return nil
	}
	return rc.racers[i]
}

func (rc *race) drop(c Client) {
	if p := rc.racerOf(c); p != nil {
		p.left = true
		p.client = awayClient{}
		p.out = p.out || !p.done()
	}
}

func (rc *race) returning(player uuid.UUID) *racer {
	i := slices.IndexFunc(rc.racers, func(p *racer) bool { return p.PlayerID == player && !p.left })
	if i < 0 {
		return nil
	}
	return rc.racers[i]
}

func (rc *race) awayFor(d time.Duration) []*racer {
	var away []*racer
	for _, p := range rc.racers {
		if p.away() && time.Since(p.awaySince) >= d {
			away = append(away, p)
		}
	}
	return away
}

func (rc *race) deserted() bool {
	return !slices.ContainsFunc(rc.racers, func(p *racer) bool { return p.ghost == nil && !p.out && !p.away() })
}

func (rc *race) over() bool {
	return !slices.ContainsFunc(rc.racers, func(p *racer) bool { return p.ghost == nil && !p.done() })
}

func (rc *race) stoppedTyping(timeout time.Duration) []*racer {
	var stopped []*racer
	for _, p := range rc.racers {
		if p.ghost == nil && !p.done() && time.Since(p.lastKeyAt) >= timeout {
			stopped = append(stopped, p)
		}
	}
	return stopped
}

func (rc *race) apply(p *racer, batch []engine.Keystroke, arrived time.Time, rtt time.Duration, cfg Config) error {
	elapsed := arrived.Sub(rc.startAt)
	state, keys := p.state, p.keys
	for _, k := range batch {
		if err := engine.ValidateNext(keys, k); err != nil {
			return err
		}
		typedAt := time.Duration(k.T) * time.Millisecond
		if typedAt > elapsed+cfg.ClockTolerance {
			return errKeyTooLate
		}
		state = engine.Apply(state, k)
		keys = append(keys, k)
		if state.Finished {
			if typedAt < elapsed-rtt-cfg.StallTolerance {
				return errFinishTooEarly
			}
			if err := engine.CheckPlausible(engine.ComputeStats(state)); err != nil {
				return err
			}
			rc.finishers = append(rc.finishers, p)
			break
		}
	}
	p.state, p.keys = state, keys
	if len(batch) > 0 {
		p.lastKeyAt = arrived
	}
	return nil
}

func (rc *race) countdown() *racepb.Countdown {
	m := &racepb.Countdown{
		RaceId:  rc.id.String(),
		StartAt: rc.startAt.UnixMilli(),
		TextId:  rc.text.ID,
		Text:    rc.text.Body,
	}
	for _, p := range rc.racers {
		m.ParticipantIds = append(m.ParticipantIds, p.PlayerID.String())
		if p.ghost != nil {
			m.Ghosts = append(m.Ghosts, p.member())
		}
	}
	return m
}

func (rc *race) resumed(p *racer) *racepb.RaceResumed {
	m := &racepb.RaceResumed{Race: rc.countdown()}
	for _, k := range p.keys {
		m.Keystrokes = append(m.Keystrokes, &racepb.Keystroke{Key: k.Key, T: uint32(k.T)})
	}
	for _, racer := range rc.racers {
		m.Racers = append(m.Racers, racer.member())
	}
	return m
}

func (rc *race) moved() bool {
	moved := false
	for _, p := range rc.racers {
		moved = moved || p.state.CorrectLength != p.shown
		p.shown = p.state.CorrectLength
	}
	return moved
}

func (rc *race) progress() *racepb.Progress {
	players := make([]*racepb.PlayerProgress, len(rc.racers))
	for i, p := range rc.racers {
		players[i] = &racepb.PlayerProgress{PlayerId: p.PlayerID.String(), CorrectLength: uint32(p.state.CorrectLength)}
	}
	return &racepb.Progress{RaceId: rc.id.String(), Players: players}
}

func (rc *race) finish(p *racer) *racepb.PlayerFinished {
	stats := engine.ComputeStats(p.state)
	return &racepb.PlayerFinished{
		RaceId:     rc.id.String(),
		PlayerId:   p.PlayerID.String(),
		DurationMs: uint32(stats.DurationMs),
		Wpm:        stats.WPM,
		Accuracy:   stats.Accuracy,
	}
}

func (rc *race) rank() []*racer {
	ranked := slices.Clone(rc.finishers)
	slices.SortStableFunc(ranked, func(a, b *racer) int {
		return cmp.Compare(a.state.DurationMs, b.state.DurationMs)
	})
	for i, p := range ranked {
		p.position = i + 1
	}
	for _, p := range rc.racers {
		if p.position == 0 {
			p.out = true
			ranked = append(ranked, p)
		}
	}
	return ranked
}

func (rc *race) results(ranked []*racer, reader uuid.UUID) *racepb.ServerMessage {
	placings := make([]*racepb.Placing, len(ranked))
	for i, p := range ranked {
		placings[i] = &racepb.Placing{PlayerId: p.PlayerID.String(), Nickname: p.Nickname, DidNotFinish: p.out, Ghost: p.ghost != nil}
		if !p.out {
			stats := engine.ComputeStats(p.state)
			placings[i].Position = uint32(p.position)
			placings[i].DurationMs = uint32(stats.DurationMs)
			placings[i].Wpm = stats.WPM
			placings[i].Accuracy = stats.Accuracy
		}
	}
	results := &racepb.RaceResults{RaceId: rc.id.String(), Placings: placings}
	if o, ok := rc.outcomes[reader]; ok {
		results.Mine = toOutcome(o)
	}
	return &racepb.ServerMessage{Body: &racepb.ServerMessage_RaceResults{RaceResults: results}}
}

func (rc *race) record(roomCode, kind string, ranked []*racer) store.NewRace {
	participants := make([]store.NewRaceParticipant, len(ranked))
	for i, p := range ranked {
		participants[i] = store.NewRaceParticipant{PlayerID: p.PlayerID}
		if !p.out {
			participants[i].Position = p.position
			participants[i].Stats = engine.ComputeStats(p.state)
			participants[i].Events = p.keys
		}
		if p.ghost != nil {
			participants[i].PlayerID = uuid.Nil
			participants[i].Ghost = true
			participants[i].GhostResultID = p.ghost.resultID
		}
	}
	return store.NewRace{
		ID:           rc.id,
		RoomCode:     roomCode,
		Kind:         kind,
		TextID:       rc.text.ID,
		RulesVersion: engine.RulesVersion,
		StartedAt:    rc.startAt,
		FinishedAt:   rc.startAt.Add(time.Since(rc.startAt)),
		Participants: participants,
	}
}
