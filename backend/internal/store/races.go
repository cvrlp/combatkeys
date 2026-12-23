package store

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/cvrlp/combatkeys/backend/internal/cheat"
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
}

func (r NewRace) hasGhosts() bool {
	return slices.ContainsFunc(r.Participants, func(p NewRaceParticipant) bool { return p.Ghost })
}

type checkedParticipant struct {
	NewRaceParticipant
	encoded     []byte
	consistency float64
	verdict     cheat.Verdict
}

func checkParticipants(participants []NewRaceParticipant) ([]checkedParticipant, error) {
	checked := make([]checkedParticipant, len(participants))
	for i, p := range participants {
		checked[i].NewRaceParticipant = p
		if p.Ghost || p.Position == 0 {
			continue
		}
		encoded, err := encodeEvents(p.Events)
		if err != nil {
			return nil, err
		}
		checked[i].encoded = encoded
		checked[i].consistency, checked[i].verdict = checks(p.Events, p.Stats.DurationMs)
	}
	return checked, nil
}

func (s *Store) SaveRace(ctx context.Context, r NewRace) error {
	participants, err := checkParticipants(r.Participants)
	if err != nil {
		return err
	}

	return s.inTx(ctx, func(q *dbgen.Queries) error {
		ratings, err := lockRatings(ctx, q, r)
		if err != nil {
			return err
		}
		err = q.CreateRace(ctx, dbgen.CreateRaceParams{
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
		for _, p := range participants {
			if err := saveParticipant(ctx, q, r, p); err != nil {
				return err
			}
		}
		return rateRace(ctx, q, r.ID, participants, ratings)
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

func saveParticipant(ctx context.Context, q *dbgen.Queries, r NewRace, p checkedParticipant) error {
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
		Consistency:  &p.consistency,
		CheatCheck:   new(string(p.verdict)),
	})
	if err != nil {
		return err
	}
	err = q.CreateKeystrokes(ctx, dbgen.CreateKeystrokesParams{
		ResultID:   res.ID,
		Events:     p.encoded,
		EventCount: int32(len(p.Events)),
	})
	if err != nil {
		return err
	}
	return q.CreateAnticheatJob(ctx, res.ID)
}
