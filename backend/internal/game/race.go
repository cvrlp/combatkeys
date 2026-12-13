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
	position  int
}

func (p *racer) done() bool {
	return p.out || p.state.Finished
}

type race struct {
	id        uuid.UUID
	text      store.Text
	startAt   time.Time
	racers    []*racer
	finishers []*racer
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
	if p := rc.racerOf(c); p != nil && !p.done() {
		p.out = true
	}
}

func (rc *race) deserted() bool {
	return !slices.ContainsFunc(rc.racers, func(p *racer) bool { return p.ghost == nil && !p.out })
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

func (rc *race) progress() *racepb.Progress {
	changed := false
	players := make([]*racepb.PlayerProgress, len(rc.racers))
	for i, p := range rc.racers {
		changed = changed || p.state.CorrectLength != p.shown
		p.shown = p.state.CorrectLength
		players[i] = &racepb.PlayerProgress{PlayerId: p.PlayerID.String(), CorrectLength: uint32(p.shown)}
	}
	if !changed {
		return nil
	}
	return &racepb.Progress{RaceId: rc.id.String(), Players: players}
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

func (rc *race) results(ranked []*racer) *racepb.RaceResults {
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
	return &racepb.RaceResults{RaceId: rc.id.String(), Placings: placings}
}

func (rc *race) record(roomCode, kind string, ranked []*racer, finishedAt time.Time) store.NewRace {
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
		FinishedAt:   finishedAt,
		Participants: participants,
	}
}
