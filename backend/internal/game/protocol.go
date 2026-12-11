package game

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
)

const ProtocolVersion = 1

var (
	errBadMessage          = errors.New("bad message")
	errUnsupportedProtocol = errors.New("unsupported protocol version")
)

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
