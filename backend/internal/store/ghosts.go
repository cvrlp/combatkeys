package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

const (
	maxGhostPauseMs    = 5_000
	candidatesPerGhost = 4
	resultsPerAverage  = 10
)

type RecordingQuery struct {
	TargetWPM      float64
	Count          int
	ExcludeText    string
	ExcludePlayers []uuid.UUID
}

type Recording struct {
	ResultID uuid.UUID
	Mode     string
	Events   []engine.Keystroke
}

func (s *Store) PickRecordings(ctx context.Context, q RecordingQuery) (Text, []Recording, error) {
	target := max(q.TargetWPM, 1)
	text, err := s.queries.GhostText(ctx, dbgen.GhostTextParams{
		Wanted:         int32(q.Count),
		TargetWpm:      target,
		RulesVersion:   engine.RulesVersion,
		ExcludeText:    q.ExcludeText,
		ExcludePlayers: q.ExcludePlayers,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		text, err = s.RandomText(ctx, q.ExcludeText)
		return text, nil, err
	}
	if err != nil {
		return Text{}, nil, err
	}

	rows, err := s.queries.GhostRecordings(ctx, dbgen.GhostRecordingsParams{
		TextID:         text.ID,
		RulesVersion:   engine.RulesVersion,
		ExcludePlayers: q.ExcludePlayers,
		TargetWpm:      target,
		MaxRows:        int32(q.Count * candidatesPerGhost),
	})
	if err != nil {
		return Text{}, nil, err
	}
	var recordings []Recording
	for _, row := range rows {
		if len(recordings) == q.Count {
			break
		}
		events, err := decodeEvents(row.Events)
		if err != nil {
			return Text{}, nil, err
		}
		if playable(text.Body, events) {
			recordings = append(recordings, Recording{ResultID: row.ID, Mode: row.Mode, Events: events})
		}
	}
	return text, recordings, nil
}

func playable(body string, events []engine.Keystroke) bool {
	state := engine.NewState(body)
	var last int64
	for _, e := range events {
		if state.Finished || e.T-last > maxGhostPauseMs {
			return false
		}
		state = engine.Apply(state, e)
		last = e.T
	}
	return state.Finished
}

func (s *Store) AverageWPM(ctx context.Context, players []uuid.UUID) (map[uuid.UUID]float64, error) {
	rows, err := s.queries.AverageWPM(ctx, dbgen.AverageWPMParams{
		LastResults: resultsPerAverage,
		PlayerIds:   players,
	})
	if err != nil {
		return nil, err
	}
	averages := make(map[uuid.UUID]float64, len(rows))
	for _, row := range rows {
		averages[row.PlayerID] = row.Wpm
	}
	return averages, nil
}
