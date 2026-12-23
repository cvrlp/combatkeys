package game

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const ProtocolVersion = 2

var (
	errBadMessage          = errors.New("bad message")
	errUnsupportedProtocol = errors.New("unsupported protocol version")
)

var protocolTitles = map[rating.Title]racepb.RaceTitle{
	rating.Keystarter:  racepb.RaceTitle_RACE_TITLE_KEYSTARTER,
	rating.Typist:      racepb.RaceTitle_RACE_TITLE_TYPIST,
	rating.Wordsmith:   racepb.RaceTitle_RACE_TITLE_WORDSMITH,
	rating.Typemaster:  racepb.RaceTitle_RACE_TITLE_TYPEMASTER,
	rating.GodOfTyping: racepb.RaceTitle_RACE_TITLE_GOD_OF_TYPING,
}

func toOutcome(o store.RaceOutcome) *racepb.RaceOutcome {
	m := &racepb.RaceOutcome{}
	if change := o.Rating; change != nil {
		m.Before = toStanding(change.Before, change.Races-1)
		m.After = toStanding(change.After, change.Races)
	}
	if past := o.Past; past != nil {
		m.Past = &racepb.PastRaces{BestWpm: past.BestWPM, LastWpm: past.LastWPM, WeekAccuracy: past.WeekAccuracy}
	}
	return m
}

func toStanding(current float64, races int) *racepb.RaceStanding {
	s := &racepb.RaceStanding{Races: uint32(races)}
	if races < rating.PlacementRaces {
		return s
	}
	s.Rating = int32(rating.Shown(current))
	s.Title = protocolTitles[rating.TitleOf(current)]
	if next, ok := rating.NextTitle(current); ok {
		s.Next = &racepb.RaceGoal{Title: protocolTitles[next.Title], From: int32(next.From), Rating: int32(next.Rating)}
	}
	return s
}

func decodeClientMessage(data []byte) (*racepb.ClientMessage, error) {
	m := &racepb.ClientMessage{}
	if err := proto.Unmarshal(data, m); err != nil {
		return nil, fmt.Errorf("%w: %w", errBadMessage, err)
	}
	if m.GetProtocolVersion() != ProtocolVersion {
		return nil, fmt.Errorf("%w: %d", errUnsupportedProtocol, m.GetProtocolVersion())
	}
	if m.GetBody() == nil {
		return nil, fmt.Errorf("%w: no body", errBadMessage)
	}
	return m, nil
}

func encodeServerMessage(m *racepb.ServerMessage) ([]byte, error) {
	return proto.Marshal(&racepb.ServerMessage{ProtocolVersion: ProtocolVersion, Body: m.GetBody()})
}
