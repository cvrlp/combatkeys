package game

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const wholeRecording = engine.MaxDurationMs * time.Millisecond

type ghost struct {
	resultID uuid.UUID
	wpm      int
	unplayed []engine.Keystroke
}

func newGhost(text store.Text, rec store.Recording, cfg Config) (*racer, bool) {
	keys := slices.Clone(rec.Events)
	if rec.Mode == "solo" {
		for i := range keys {
			keys[i].T += cfg.GhostReaction.Milliseconds()
		}
	}

	rehearsal := &racer{state: engine.NewState(text.Body), ghost: &ghost{unplayed: keys}}
	err := newRace(text, time.Now(), nil, nil).play(rehearsal, wholeRecording, cfg)
	if err != nil || !rehearsal.state.Finished {
		return nil, false
	}

	wpm := int(math.Round(engine.ComputeStats(rehearsal.state).WPM))
	return &racer{
		seat:  seat{Member: Member{PlayerID: uuid.New(), Nickname: fmt.Sprintf("Ghost · %d WPM", wpm)}},
		state: engine.NewState(text.Body),
		ghost: &ghost{resultID: rec.ResultID, wpm: wpm, unplayed: keys},
	}, true
}

func (g *ghost) take(until time.Duration) []engine.Keystroke {
	n := 0
	for n < len(g.unplayed) && g.unplayed[n].T <= until.Milliseconds() {
		n++
	}
	due := g.unplayed[:n]
	g.unplayed = g.unplayed[n:]
	return due
}

func (rc *race) play(p *racer, until time.Duration, cfg Config) error {
	due := p.ghost.take(until)
	if len(due) == 0 {
		return nil
	}
	typedAt := time.Duration(due[len(due)-1].T) * time.Millisecond
	return rc.apply(p, due, rc.startAt.Add(typedAt), 0, cfg)
}

func (rc *race) racingGhosts() []*racer {
	var racing []*racer
	for _, p := range rc.racers {
		if p.ghost != nil && !p.done() {
			racing = append(racing, p)
		}
	}
	return racing
}
