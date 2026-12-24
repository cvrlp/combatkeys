package store

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

type NewRace struct {
	ID           uuid.UUID
	RoomCode     string
	Kind         string
	TextID       string
	RulesVersion int
	StartedAt    time.Time
	FinishedAt   time.Time
	Participants []NewRaceParticipant
}

type NewRaceParticipant struct {
	PlayerID      uuid.UUID
	Ghost         bool
	GhostResultID uuid.UUID
	Position      int
	Stats         engine.Stats
	Events        []engine.Keystroke
	Checks        *Checks
}

func (r NewRace) hasGhosts() bool {
	return slices.ContainsFunc(r.Participants, func(p NewRaceParticipant) bool { return p.Ghost })
}

func encodeFinishers(participants []NewRaceParticipant) ([][]byte, error) {
	encoded := make([][]byte, len(participants))
	for i, p := range participants {
		if p.Ghost || p.Position == 0 {
			continue
		}
		events, err := encodeEvents(p.Events)
		if err != nil {
			return nil, err
		}
		encoded[i] = events
	}
	return encoded, nil
}

func (s *Store) SaveRace(ctx context.Context, r NewRace, rate RateRace) error {
	encoded, err := encodeFinishers(r.Participants)
	if err != nil {
		return err
	}

	return s.inTx(ctx, func(q *dbgen.Queries) error {
		var current map[uuid.UUID]float64
		if rate != nil {
			var err error
			if current, err = lockRatings(ctx, q, r.Participants); err != nil {
				return err
			}
		}
		err := q.CreateRace(ctx, dbgen.CreateRaceParams{
			ID:         r.ID,
			RoomCode:   r.RoomCode,
			Kind:       r.Kind,
			TextID:     r.TextID,
			StartedAt:  r.StartedAt,
			FinishedAt: r.FinishedAt,
		})
		if err != nil {
			return err
		}
		for i, p := range r.Participants {
			if err := saveParticipant(ctx, q, r, p, encoded[i]); err != nil {
				return err
			}
		}
		if rate == nil {
			return nil
		}
		return saveRatings(ctx, q, r.ID, current, rate(current))
	})
}

type RaceOutcome struct {
	Rating *RatingChange
	Past   *PastRaces
}

type RatingChange struct {
	Before float64
	After  float64
	Races  int
}

type PastRaces struct {
	BestWPM      float64
	LastWPM      float64
	WeekAccuracy float64
}

func (s *Store) RaceOutcomes(ctx context.Context, raceID uuid.UUID) (map[uuid.UUID]RaceOutcome, error) {
	rows, err := s.queries.RaceOutcomes(ctx, raceID)
	if err != nil {
		return nil, err
	}
	outcomes := make(map[uuid.UUID]RaceOutcome, len(rows))
	for _, r := range rows {
		var o RaceOutcome
		if r.RatingBefore != nil && r.RatingAfter != nil {
			o.Rating = &RatingChange{Before: *r.RatingBefore, After: *r.RatingAfter, Races: int(r.RatedRaces)}
		}
		if r.Races > 0 {
			o.Past = &PastRaces{BestWPM: r.BestWpm, LastWPM: r.LastWpm, WeekAccuracy: r.WeekAccuracy}
		}
		outcomes[r.PlayerID] = o
	}
	return outcomes, nil
}

func saveParticipant(ctx context.Context, q *dbgen.Queries, r NewRace, p NewRaceParticipant, events []byte) error {
	position := int32(p.Position)
	finishedAt := r.StartedAt.Add(time.Duration(p.Stats.DurationMs) * time.Millisecond)
	if p.Ghost {
		return q.CreateGhostParticipant(ctx, dbgen.CreateGhostParticipantParams{
			RaceID:     r.ID,
			ResultID:   p.GhostResultID,
			Position:   &position,
			FinishedAt: &finishedAt,
		})
	}
	if p.Position == 0 {
		_, err := q.CreateRaceParticipant(ctx, dbgen.CreateRaceParticipantParams{
			RaceID:       r.ID,
			PlayerID:     p.PlayerID,
			DidNotFinish: true,
		})
		return err
	}

	added, err := q.CreateRaceParticipant(ctx, dbgen.CreateRaceParticipantParams{
		RaceID:     r.ID,
		PlayerID:   p.PlayerID,
		Position:   &position,
		FinishedAt: &finishedAt,
	})
	if err != nil || added == 0 {
		return err
	}

	consistency, verdict := p.Checks.columns()
	res, err := q.CreateRaceResult(ctx, dbgen.CreateRaceResultParams{
		PlayerID:     p.PlayerID,
		TextID:       &r.TextID,
		RaceID:       &r.ID,
		RulesVersion: int32(r.RulesVersion),
		Wpm:          p.Stats.WPM,
		RawWpm:       p.Stats.RawWPM,
		Accuracy:     p.Stats.Accuracy,
		DurationMs:   int32(p.Stats.DurationMs),
		VsGhosts:     r.hasGhosts(),
		Consistency:  consistency,
		CheatCheck:   verdict,
	})
	if err != nil {
		return err
	}
	err = q.CreateKeystrokes(ctx, dbgen.CreateKeystrokesParams{
		ResultID:   res.ID,
		Events:     events,
		EventCount: int32(len(p.Events)),
	})
	if err != nil {
		return err
	}
	return q.CreateAnticheatJob(ctx, res.ID)
}
