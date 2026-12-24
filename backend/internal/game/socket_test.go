package game_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

type tab struct {
	*fakeClient
	conn    *websocket.Conn
	network net.Conn
	closed  chan error
}

func openTab(t *testing.T, svc *game.Service, m game.Member) *tab {
	t.Helper()
	return openTabWith(t.Context(), t, svc, m, nil)
}

func openTabWith(ctx context.Context, t *testing.T, svc *game.Service, m game.Member, onPing func(context.Context, []byte) bool) *tab {
	t.Helper()
	b := openSilentTab(ctx, t, svc, m, onPing)
	go b.listen(t)
	return b
}

func openSilentTab(ctx context.Context, t *testing.T, svc *game.Service, m game.Member, onPing func(context.Context, []byte) bool) *tab {
	t.Helper()
	server := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("Accept: %v", err)
			return
		}
		svc.Serve(r.Context(), conn, m)
		if err := conn.CloseNow(); !errors.Is(err, net.ErrClosed) {
			t.Errorf("Serve returned before the connection was closed")
		}
	}))
	server.Config.BaseContext = func(net.Listener) context.Context { return ctx }

	b := &tab{fakeClient: &fakeClient{}, closed: make(chan error, 1)}
	client := server.Client()
	transport := client.Transport.(*http.Transport)
	dial := transport.DialContext
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := dial(ctx, network, address)
		b.network = conn
		return conn, err
	}
	conn, _, err := websocket.Dial(t.Context(), server.URL, &websocket.DialOptions{HTTPClient: client, OnPingReceived: onPing})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	b.conn = conn
	return b
}

func (b *tab) listen(t *testing.T) {
	for {
		_, data, err := b.conn.Read(context.Background())
		if err != nil {
			b.closed <- err
			return
		}
		m := &racepb.ServerMessage{}
		if err := proto.Unmarshal(data, m); err != nil {
			t.Errorf("unreadable server message: %v", err)
		}
		b.Send(m)
	}
}

func (b *tab) sendFrame(t *testing.T, kind websocket.MessageType, data []byte) {
	t.Helper()
	if err := b.conn.Write(t.Context(), kind, data); err != nil {
		t.Fatalf("Write: %v", err)
	}
}

func (b *tab) send(t *testing.T, messages ...*racepb.ClientMessage) {
	t.Helper()
	for _, m := range messages {
		b.sendFrame(t, websocket.MessageBinary, frame(t, m))
	}
}

func (b *tab) enter(t *testing.T, code string) {
	t.Helper()
	b.send(t, hello(), joinRoom(code))
	b.take()
}

func (b *tab) stall(bufferSize int) {
	b.network.(interface{ SetReadBufferSize(int) }).SetReadBufferSize(bufferSize)
}

func (b *tab) expectClosed(t *testing.T, code websocket.StatusCode, reason string) {
	t.Helper()
	synctest.Wait()
	select {
	case err := <-b.closed:
		want := websocket.CloseError{Code: code, Reason: reason}
		if got, _ := errors.AsType[websocket.CloseError](err); got != want {
			t.Errorf("closed with %v, want %v", err, want)
		}
	default:
		t.Errorf("still open, want it closed with %v %q", code, reason)
	}
}

func (b *tab) expectOpen(t *testing.T) {
	t.Helper()
	synctest.Wait()
	if len(b.closed) > 0 {
		t.Fatalf("closed with %v, want it open", <-b.closed)
	}
}

func frame(t *testing.T, m *racepb.ClientMessage) []byte {
	t.Helper()
	data, err := proto.Marshal(&racepb.ClientMessage{ProtocolVersion: game.ProtocolVersion, Body: m.GetBody()})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func hello() *racepb.ClientMessage {
	return &racepb.ClientMessage{Body: &racepb.ClientMessage_Hello{Hello: &racepb.Hello{}}}
}

func ping(clientTime float64) *racepb.ClientMessage {
	return &racepb.ClientMessage{Body: &racepb.ClientMessage_Ping{Ping: &racepb.Ping{ClientTime: clientTime}}}
}

func joinRoom(code string) *racepb.ClientMessage {
	return &racepb.ClientMessage{Body: &racepb.ClientMessage_JoinRoom{JoinRoom: &racepb.JoinRoom{Code: code}}}
}

func ready() *racepb.ClientMessage {
	return &racepb.ClientMessage{Body: &racepb.ClientMessage_Ready{Ready: &racepb.Ready{}}}
}

func leave() *racepb.ClientMessage {
	return &racepb.ClientMessage{Body: &racepb.ClientMessage_Leave{Leave: &racepb.Leave{}}}
}

func keystrokes(raceID string, keys ...engine.Keystroke) *racepb.ClientMessage {
	batch := &racepb.KeystrokeBatch{RaceId: raceID}
	for _, k := range keys {
		batch.Keystrokes = append(batch.Keystrokes, &racepb.Keystroke{Key: k.Key, T: uint32(k.T)})
	}
	return &racepb.ClientMessage{Body: &racepb.ClientMessage_KeystrokeBatch{KeystrokeBatch: batch}}
}

func pings(n int) []*racepb.ClientMessage {
	messages := make([]*racepb.ClientMessage, n)
	for i := range messages {
		messages[i] = ping(float64(i))
	}
	return messages
}

func TestHelloAndPing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tab := openTab(t, newService(game.DefaultConfig()), ann)
		expect := func(want *racepb.ServerMessage) {
			t.Helper()
			want.ProtocolVersion = game.ProtocolVersion
			if got := tab.take(); len(got) != 1 || !proto.Equal(got[0], want) {
				t.Errorf("got %v, want %v", got, want)
			}
		}

		synctest.Sleep(1234 * time.Millisecond)
		tab.send(t, hello())
		expect(&racepb.ServerMessage{Body: &racepb.ServerMessage_Welcome{Welcome: &racepb.Welcome{
			PlayerId: ann.PlayerID.String(), Nickname: "Ann", ServerTime: time.Now().UnixMilli(),
		}}})

		synctest.Sleep(777 * time.Millisecond)
		tab.send(t, ping(123.5))
		expect(&racepb.ServerMessage{Body: &racepb.ServerMessage_Pong{Pong: &racepb.Pong{
			ClientTime: 123.5, ServerTime: time.Now().UnixMilli(),
		}}})

		tab.send(t, hello(), ping(1))
		tab.expect(t, "error BAD_REQUEST", "pong 1")
	})
}

func TestHelloTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		svc := newService(cfg)
		silent, polite := openTab(t, svc, ann), openTab(t, svc, bob)
		synctest.Sleep(cfg.HelloTimeout - time.Nanosecond)
		silent.expectOpen(t)
		polite.send(t, hello())
		synctest.Sleep(time.Nanosecond)
		silent.expectClosed(t, websocket.StatusPolicyViolation, "no Hello in time")
		synctest.Sleep(time.Hour)
		polite.expectOpen(t)
	})
}

func TestBreakingTheRulesClosesTheConnection(t *testing.T) {
	binary := func(data []byte) func(*testing.T, *tab) {
		return func(t *testing.T, b *tab) { b.sendFrame(t, websocket.MessageBinary, data) }
	}
	messages := func(m ...*racepb.ClientMessage) func(*testing.T, *tab) {
		return func(t *testing.T, b *tab) { b.send(t, m...) }
	}
	newer := &racepb.ClientMessage{ProtocolVersion: game.ProtocolVersion + 1, Body: hello().GetBody()}
	newerData, err := proto.Marshal(newer)
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		hello   bool
		send    func(*testing.T, *tab)
		replies []string
		code    websocket.StatusCode
		reason  string
	}{
		"something else before Hello": {false, messages(ping(1)), nil, websocket.StatusPolicyViolation, "the first message must be Hello"},
		"a newer protocol": {false, binary(newerData), []string{"error UNSUPPORTED_PROTOCOL"},
			websocket.StatusPolicyViolation, "unsupported protocol version"},
		"not a protocol message": {true, binary([]byte{0xff, 0xff}), nil, websocket.StatusPolicyViolation, "unreadable message"},
		"an empty message":       {true, messages(&racepb.ClientMessage{}), nil, websocket.StatusPolicyViolation, "unreadable message"},
		"a text message": {true, func(t *testing.T, b *tab) { b.sendFrame(t, websocket.MessageText, frame(t, ping(1))) }, nil,
			websocket.StatusPolicyViolation, "only binary messages are allowed"},
		"a message over the size limit": {true, binary(make([]byte, 4097)), nil, websocket.StatusMessageTooBig, "read limited at 4097 bytes"},
		"too many keystrokes at once":   {true, messages(keystrokes("", typed(strings.Repeat("a", 201), 0)...)), nil, websocket.StatusPolicyViolation, "too many keystrokes in one message"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tab := openTab(t, newService(game.DefaultConfig()), ann)
				if test.hello {
					tab.send(t, hello())
					tab.expect(t, "welcome Ann")
				}
				test.send(t, tab)
				tab.expect(t, test.replies...)
				tab.expectClosed(t, test.code, test.reason)
			})
		})
	}
}

func TestMessagesUpToTheLimitsAreAllowed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tab := openTab(t, newService(game.DefaultConfig()), ann)
		longest := joinRoom(strings.Repeat("K", 4088))
		if size := len(frame(t, longest)); size != 4096 {
			t.Fatalf("the longest message is %d bytes, want 4096", size)
		}
		biggest := slices.Repeat([]engine.Keystroke{{Key: engine.Backspace, T: engine.MaxDurationMs}}, 200)
		tab.send(t, hello(), longest, keystrokes(uuid.NewString(), biggest...))
		tab.expect(t, "welcome Ann", "error ROOM_NOT_FOUND", "error BAD_REQUEST")
	})
}

func TestTheMessageRateLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tab := openTab(t, newService(game.DefaultConfig()), ann)
		tab.send(t, hello())
		tab.send(t, pings(29)...)
		if got := len(tab.take()); got != 30 {
			t.Errorf("got %d replies to the first 30 messages, want 30", got)
		}
		synctest.Sleep(time.Second)
		tab.send(t, pings(30)...)
		if got := len(tab.take()); got != 30 {
			t.Errorf("got %d replies a second later, want 30", got)
		}
		tab.send(t, ping(1))
		tab.expect(t)
		tab.expectClosed(t, websocket.StatusPolicyViolation, "too many messages")
	})
}

func TestJoiningAndLeavingOverASocket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		cfg.MaxPlayers = 1
		svc := newService(cfg)
		code := createRoom(t, svc)
		annTab, bobTab := openTab(t, svc, ann), openTab(t, svc, bob)

		annTab.send(t, hello(), ready(), leave(), keystrokes("", typed("the", 0)...))
		annTab.expect(t, "welcome Ann", "error BAD_REQUEST", "error BAD_REQUEST", "error BAD_REQUEST")
		annTab.send(t, joinRoom("nope"), joinRoom("AAAAAA"), joinRoom(strings.ToLower(code)), joinRoom(code))
		annTab.expect(t, "error ROOM_NOT_FOUND", "error ROOM_NOT_FOUND", "waiting host=Ann members=Ann", "error BAD_REQUEST")

		bobTab.send(t, hello(), joinRoom(code))
		bobTab.expect(t, "welcome Bob", "error ROOM_FULL")
		annTab.send(t, leave(), ready())
		annTab.expect(t, "error BAD_REQUEST")
		bobTab.send(t, joinRoom(code))
		bobTab.expect(t, "waiting host=Bob members=Bob")
	})
}

func TestRenamingReachesEveryOpenTab(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := newService(game.DefaultConfig())
		first, second := createRoom(t, svc), createRoom(t, svc)
		inFirst, inSecond, joining, bobTab := openTab(t, svc, ann), openTab(t, svc, ann), openTab(t, svc, ann), openTab(t, svc, bob)
		inFirst.enter(t, first)
		inSecond.enter(t, second)
		bobTab.enter(t, first)
		inFirst.take()

		svc.Rename(ann.PlayerID, "Annie")
		inFirst.expect(t, "waiting host=Annie members=Annie,Bob")
		bobTab.expect(t, "waiting host=Annie members=Annie,Bob")
		inSecond.expect(t, "waiting host=Annie members=Annie")
		joining.send(t, hello(), joinRoom(second))
		joining.expect(t, "welcome Annie", "waiting host=Annie members=Annie")

		inFirst.send(t, leave())
		bobTab.expect(t, "waiting host=Bob members=Bob")
		svc.Rename(ann.PlayerID, "Anna")
		inFirst.expect(t)
		bobTab.expect(t)
		inFirst.send(t, joinRoom(first))
		inFirst.expect(t, "waiting host=Anna members=Bob,Anna")
	})
}

func TestTwoPlayersRaceOverSockets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		st := &fakeStore{texts: []store.Text{foxText}}
		svc := game.NewService(st, st, cfg, slog.New(slog.DiscardHandler))
		code := createRoom(t, svc)
		annTab, bobTab := openTab(t, svc, ann), openTab(t, svc, bob)
		bobTab.send(t, hello(), joinRoom(code))
		bobTab.expect(t, "welcome Bob", "waiting host=Bob members=Bob")
		annTab.send(t, hello(), joinRoom(code))
		annTab.expect(t, "welcome Ann", "waiting host=Ann members=Bob,Ann")
		bobTab.expect(t, "waiting host=Ann members=Bob,Ann")

		annTab.send(t, ready())
		bobTab.expect(t, "countdown", "countdown host=Ann members=Bob,Ann")
		synctest.Sleep(cfg.Countdown)
		bobTab.expect(t, "racing host=Ann members=Bob,Ann")
		annTab.take()

		keys := typed(foxText.Body, 9000)
		start := time.Now()
		for _, k := range keys {
			time.Sleep(time.Until(start.Add(time.Duration(k.T) * time.Millisecond)))
			annTab.send(t, keystrokes(annTab.race(), k))
		}
		synctest.Sleep(time.Second)
		bobTab.send(t, keystrokes(bobTab.race(), typed(foxText.Body, 9500)...))
		for _, b := range []*tab{annTab, bobTab} {
			var got []string
			for _, m := range b.take() {
				if m.GetProgress() == nil {
					got = append(got, describe(m))
				}
			}
			want := []string{"Ann finished in 9000ms", "Bob finished in 9500ms", "results Ann=1 Bob=2", "finished host=Ann members=Bob,Ann"}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("messages:\n got %q\nwant %q", got, want)
			}
		}
		if len(st.saved) != 1 || !reflect.DeepEqual(st.saved[0].Participants[0].Events, keys) {
			t.Errorf("saved %+v, want one race with Ann's keystrokes %v", st.saved, keys)
		}
	})
}

func TestTheRoundTripTimeCountsUpToALimit(t *testing.T) {
	tests := map[string]struct {
		replyDelay, late time.Duration
		want             string
	}{
		"late by the delay and the allowance":        {500 * time.Millisecond, 2500 * time.Millisecond, "results Ann=1"},
		"later than that":                            {500 * time.Millisecond, 2501 * time.Millisecond, "results Ann=dnf"},
		"slow replies, late by the limit":            {4 * time.Second, 3000 * time.Millisecond, "results Ann=1"},
		"slow replies can't buy more than the limit": {4 * time.Second, 3001 * time.Millisecond, "results Ann=dnf"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := game.DefaultConfig()
				cfg.KeepaliveInterval = time.Minute
				svc := newService(cfg)
				tab := openTabWith(t.Context(), t, svc, ann, func(context.Context, []byte) bool {
					time.Sleep(test.replyDelay)
					return true
				})
				tab.send(t, hello(), joinRoom(createRoom(t, svc)), ready())
				synctest.Sleep(cfg.Countdown)
				tab.take()
				synctest.Sleep(9*time.Second + test.late)
				tab.send(t, keystrokes(tab.race(), typed(foxText.Body, 9000)...))
				got := tab.take()
				if len(got) != 3 || describe(got[1]) != test.want {
					t.Errorf("got %v, want a finish or an error, then %q, then the room", got, test.want)
				}
			})
		})
	}
}

func TestAClosedTabLeavesItsRoom(t *testing.T) {
	tests := map[string]func(*tab) error{
		"closed properly": func(b *tab) error { return b.conn.Close(websocket.StatusGoingAway, "") },
		"connection lost": func(b *tab) error { return b.network.Close() },
		"broke a rule": func(b *tab) error {
			return b.conn.Write(context.Background(), websocket.MessageText, nil)
		},
	}
	for name, closeTab := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				svc := newService(game.DefaultConfig())
				code := createRoom(t, svc)
				annTab, bobTab := openTab(t, svc, ann), openTab(t, svc, bob)
				annTab.enter(t, code)
				bobTab.enter(t, code)
				if err := closeTab(annTab); err != nil {
					t.Fatal(err)
				}
				bobTab.expect(t, "waiting host=Bob members=Bob")
				if open := svc.OpenSockets(); open != 1 {
					t.Errorf("the service still holds %d sockets, want only Bob's", open)
				}
			})
		})
	}
}

func TestOnlyLeavingGivesUpARaceAtOnce(t *testing.T) {
	tests := map[string]struct {
		goAway func(t *testing.T, b *tab)
		want   []string
	}{
		"closed properly": {func(t *testing.T, b *tab) {
			if err := b.conn.Close(websocket.StatusGoingAway, ""); err != nil {
				t.Fatal(err)
			}
		}, nil},
		"connection lost": {func(t *testing.T, b *tab) {
			if err := b.network.Close(); err != nil {
				t.Fatal(err)
			}
		}, nil},
		"left": {func(t *testing.T, b *tab) { b.send(t, leave()) }, []string{"racing host=Bob members=Bob"}},
		"left and closed": {func(t *testing.T, b *tab) {
			b.send(t, leave())
			if err := b.conn.Close(websocket.StatusGoingAway, ""); err != nil {
				t.Fatal(err)
			}
		}, []string{"racing host=Bob members=Bob"}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := game.DefaultConfig()
				svc := newService(cfg)
				code := createRoom(t, svc)
				annTab, bobTab := openTab(t, svc, ann), openTab(t, svc, bob)
				annTab.enter(t, code)
				bobTab.enter(t, code)
				annTab.send(t, ready())
				synctest.Sleep(cfg.Countdown)
				bobTab.take()

				test.goAway(t, annTab)
				bobTab.expect(t, test.want...)
				synctest.Sleep(cfg.RejoinTime)
				if got := bobTab.take(); test.want == nil && (len(got) != 1 || describe(got[0]) != "racing host=Bob members=Bob") {
					t.Errorf("Bob received %v after the time to come back, want Ann gone", got)
				}
			})
		})
	}
}

func TestAReplacedTabIsDisconnected(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := newService(game.DefaultConfig())
		code := createRoom(t, svc)
		oldTab, newTab := openTab(t, svc, ann), openTab(t, svc, ann)
		oldTab.enter(t, code)
		newTab.send(t, hello(), joinRoom(code))

		oldTab.expect(t, "error REPLACED")
		oldTab.expectClosed(t, websocket.StatusNormalClosure, "this room was opened in another tab")
		newTab.expect(t, "welcome Ann", "waiting host=Ann members=Ann")
		newTab.expectOpen(t)
		if open := svc.OpenSockets(); open != 1 {
			t.Errorf("the service still holds %d sockets, want only the new tab's", open)
		}
	})
}

func TestAReplacedConnectionThatWentQuietIsForgotten(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := newService(game.DefaultConfig())
		code := createRoom(t, svc)
		lostTab, newTab := openSilentTab(t.Context(), t, svc, ann, nil), openTab(t, svc, ann)
		lostTab.send(t, hello(), joinRoom(code))
		synctest.Wait()
		newTab.enter(t, code)

		synctest.Sleep(5 * time.Second)
		if open := svc.OpenSockets(); open != 1 {
			t.Errorf("the service still holds %d sockets, want only the new tab's", open)
		}
	})
}

func TestAConnectionThatStopsAnsweringIsClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		var silent atomic.Bool
		tab := openTabWith(t.Context(), t, newService(cfg), ann, func(context.Context, []byte) bool { return !silent.Load() })
		tab.send(t, hello())
		synctest.Sleep(9*cfg.KeepaliveInterval - time.Nanosecond)
		tab.expectOpen(t)
		silent.Store(true)
		synctest.Sleep(cfg.KeepaliveInterval)
		tab.expectOpen(t)
		synctest.Sleep(time.Nanosecond)
		tab.expectClosed(t, websocket.StatusGoingAway, "")
	})
}

func TestAStalledTabDoesNotHoldUpTheRoom(t *testing.T) {
	tests := map[string]struct {
		updates int
		reason  string
	}{
		"one message it never takes":   {1, "a message took too long to send"},
		"more messages than it queues": {4, "too slow"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := game.DefaultConfig()
				cfg.SendBuffer = 2
				var logs bytes.Buffer
				st := &fakeStore{}
				svc := game.NewService(st, st, cfg, slog.New(slog.NewTextHandler(&logs, nil)))
				code := createRoom(t, svc)
				annTab, bobTab, catTab := openTab(t, svc, ann), openTab(t, svc, bob), openTab(t, svc, cat)
				annTab.enter(t, code)
				bobTab.enter(t, code)
				annTab.take()

				annTab.stall(0)
				catTab.send(t, hello())
				for i := range test.updates {
					if i%2 == 0 {
						catTab.send(t, joinRoom(code))
						bobTab.expect(t, "waiting host=Ann members=Ann,Bob,Cat")
					} else {
						catTab.send(t, leave())
						bobTab.expect(t, "waiting host=Ann members=Ann,Bob")
					}
				}
				synctest.Sleep(cfg.WriteTimeout - time.Nanosecond)
				bobTab.expect(t)
				synctest.Sleep(time.Nanosecond)
				if got := bobTab.take(); len(got) != 1 || strings.Contains(describe(got[0]), "Ann") {
					t.Errorf("Bob received %v, want the room without Ann", got)
				}
				if !strings.Contains(logs.String(), test.reason) {
					t.Errorf("the logs don't say %q:\n%s", test.reason, logs.String())
				}
			})
		})
	}
}

func TestQueuedMessagesAreSentBeforeClosing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tab := openTab(t, newService(game.DefaultConfig()), ann)
		tab.send(t, hello())
		tab.take()
		tab.stall(0)
		tab.send(t, pings(3)...)
		tab.sendFrame(t, websocket.MessageText, nil)
		tab.expect(t)
		tab.stall(-1)
		tab.expect(t, "pong 0", "pong 1", "pong 2")
		tab.expectClosed(t, websocket.StatusPolicyViolation, "only binary messages are allowed")
	})
}

func TestServerShutdownClosesConnections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, shutDown := context.WithCancel(t.Context())
		tab := openTabWith(ctx, t, newService(game.DefaultConfig()), ann, nil)
		tab.send(t, hello())
		tab.expectOpen(t)
		shutDown()
		tab.expectClosed(t, websocket.StatusGoingAway, "")
	})
}

func TestSignOutClosesEveryConnectionOfThePlayer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := game.DefaultConfig()
		st := &fakeStore{texts: []store.Text{foxText}}
		svc := game.NewService(st, st, cfg, slog.New(slog.DiscardHandler))
		racing, lobby := createRoom(t, svc), createRoom(t, svc)
		annRacing, annWaiting, annIdle, bobTab := openTab(t, svc, ann), openTab(t, svc, ann), openTab(t, svc, ann), openTab(t, svc, bob)
		annRacing.enter(t, racing)
		bobTab.enter(t, racing)
		annWaiting.enter(t, lobby)
		annIdle.send(t, hello())
		annRacing.send(t, ready())
		synctest.Sleep(cfg.Countdown)
		for _, b := range []*tab{annRacing, annWaiting, annIdle, bobTab} {
			b.take()
		}

		svc.SignOut(ann.PlayerID)

		for _, b := range []*tab{annRacing, annWaiting, annIdle} {
			b.expect(t, "error SIGNED_OUT")
			b.expectClosed(t, websocket.StatusNormalClosure, "you were signed out")
		}
		bobTab.expect(t, "racing host=Bob members=Bob")
		if open := svc.OpenSockets(); open != 1 {
			t.Errorf("the service still holds %d sockets, want only Bob's", open)
		}

		synctest.Sleep(10 * time.Second)
		bobTab.send(t, keystrokes(bobTab.race(), typed(foxText.Body, 9500)...))
		synctest.Wait()
		if len(st.saved) != 1 {
			t.Fatalf("saved %d races, want Bob's race", len(st.saved))
		}
		places := map[uuid.UUID]int{}
		for _, p := range st.saved[0].Participants {
			places[p.PlayerID] = p.Position
		}
		if want := map[uuid.UUID]int{ann.PlayerID: 0, bob.PlayerID: 1}; !maps.Equal(places, want) {
			t.Errorf("places %v, want Ann not finishing and Bob first: %v", places, want)
		}
	})
}

func TestSignOutLeavesOthersAlone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		svc := newService(game.DefaultConfig())
		code := createRoom(t, svc)
		annTab, bobTab := openTab(t, svc, ann), openTab(t, svc, bob)
		annTab.send(t, hello())
		bobTab.enter(t, code)
		annTab.take()

		svc.SignOut(ann.PlayerID)
		svc.SignOut(uuid.New())

		bobTab.expect(t)
		bobTab.expectOpen(t)
		annTab.expect(t, "error SIGNED_OUT")
	})
}
