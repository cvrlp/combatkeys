package game

import (
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
)

func marshal(t *testing.T, m proto.Message) []byte {
	t.Helper()
	data, err := proto.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func ping(version uint32) *racepb.ClientMessage {
	return &racepb.ClientMessage{
		ProtocolVersion: version,
		Body:            &racepb.ClientMessage_Ping{Ping: &racepb.Ping{ClientTime: 12.5}},
	}
}

func TestDecodeClientMessage(t *testing.T) {
	want := ping(ProtocolVersion)
	got, err := decodeClientMessage(marshal(t, want))
	if err != nil {
		t.Fatalf("decodeClientMessage = %v, want nil", err)
	}
	if !proto.Equal(got, want) {
		t.Errorf("decodeClientMessage = %v, want %v", got, want)
	}
}

func TestDecodeClientMessageRejects(t *testing.T) {
	cases := map[string]struct {
		data []byte
		want error
	}{
		"not protobuf":               {[]byte{0xff, 0xff}, errBadMessage},
		"no body":                    {marshal(t, &racepb.ClientMessage{ProtocolVersion: ProtocolVersion}), errBadMessage},
		"no version":                 {marshal(t, ping(0)), errUnsupportedProtocol},
		"an older version":           {marshal(t, ping(ProtocolVersion-1)), errUnsupportedProtocol},
		"a newer version":            {marshal(t, ping(ProtocolVersion+1)), errUnsupportedProtocol},
		"a newer body we can't read": {marshal(t, &racepb.ClientMessage{ProtocolVersion: ProtocolVersion + 1}), errUnsupportedProtocol},
	}
	for name, c := range cases {
		if _, err := decodeClientMessage(c.data); !errors.Is(err, c.want) {
			t.Errorf("%s: decodeClientMessage = %v, want %v", name, err, c.want)
		}
	}
}

func TestEncodeServerMessageSetsTheVersion(t *testing.T) {
	pong := &racepb.Pong{ClientTime: 1.5, ServerTime: 2}
	m := &racepb.ServerMessage{Body: &racepb.ServerMessage_Pong{Pong: pong}}
	data, err := encodeServerMessage(m)
	if err != nil {
		t.Fatalf("encodeServerMessage = %v, want nil", err)
	}
	got := &racepb.ServerMessage{}
	if err := proto.Unmarshal(data, got); err != nil {
		t.Fatal(err)
	}
	if got.GetProtocolVersion() != ProtocolVersion {
		t.Errorf("protocol version = %d, want %d", got.GetProtocolVersion(), ProtocolVersion)
	}
	if !proto.Equal(got.GetPong(), pong) {
		t.Errorf("pong = %v, want %v", got.GetPong(), pong)
	}
	if m.GetProtocolVersion() != 0 {
		t.Errorf("encodeServerMessage changed the message it was given")
	}
}
