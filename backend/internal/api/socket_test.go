package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func dial(t *testing.T, srv *httptest.Server, client *http.Client, header http.Header) (*websocket.Conn, *http.Response) {
	t.Helper()
	conn, res, err := websocket.Dial(t.Context(), srv.URL+"/v1/ws", &websocket.DialOptions{HTTPClient: client, HTTPHeader: header})
	if err != nil && res == nil {
		t.Fatalf("dial: %v", err)
	}
	if conn != nil {
		t.Cleanup(func() { _ = conn.CloseNow() })
	}
	return conn, res
}

func fromWebApp() http.Header {
	return http.Header{"Origin": {webOrigin}}
}

func TestSocketChecksTheOrigin(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	guest := newGuest(t, srv)
	for name, header := range map[string]http.Header{
		"no Origin":           nil,
		"another site":        {"Origin": {"https://evil.example"}},
		"the API's own host":  {"Origin": {srv.URL}},
		"our host over https": {"Origin": {"https://localhost:3000"}},
		"a sandboxed page":    {"Origin": {"null"}},
	} {
		conn, res := dial(t, srv, guest, header)
		if conn != nil {
			t.Errorf("%s: the socket opened", name)
			continue
		}
		wantError(t, res, http.StatusForbidden, apigen.ErrorCodeForbiddenOrigin)
	}
}

func TestSocketNeedsASession(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	_, res := dial(t, srv, srv.Client(), fromWebApp())
	wantError(t, res, http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}

func TestSocketConnectionCap(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	guest := newGuest(t, srv)
	for range 5 {
		res := doWith(t, guest, http.MethodGet, srv.URL+"/v1/ws", fromWebApp(), nil)
		if res.StatusCode != http.StatusUpgradeRequired {
			t.Fatalf("a request that isn't a WebSocket: status %d, want 426", res.StatusCode)
		}
	}

	var last *websocket.Conn
	for i := range 4 {
		conn, res := dial(t, srv, guest, fromWebApp())
		if conn == nil {
			t.Fatalf("socket %d: status %d, want it open", i+1, res.StatusCode)
		}
		last = conn
	}
	_, res := dial(t, srv, guest, fromWebApp())
	wantError(t, res, http.StatusTooManyRequests, apigen.ErrorCodeTooManyConnections)
	if conn, res := dial(t, srv, newGuest(t, srv), fromWebApp()); conn == nil {
		t.Errorf("another player's socket: status %d, want it open", res.StatusCode)
	}

	if err := last.CloseNow(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, res := dial(t, srv, guest, fromWebApp())
		if conn != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("after closing a socket: status %d, want a new one to open", res.StatusCode)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type racer struct {
	client *http.Client
	conn   *websocket.Conn
}

func enterRoom(t *testing.T, srv *httptest.Server, client *http.Client, code string) *racer {
	t.Helper()
	conn, res := dial(t, srv, client, fromWebApp())
	if conn == nil {
		t.Fatalf("open the socket: status %d", res.StatusCode)
	}
	p := &racer{client: client, conn: conn}
	p.send(t, &racepb.ClientMessage{Body: &racepb.ClientMessage_Hello{Hello: &racepb.Hello{}}})
	p.send(t, &racepb.ClientMessage{Body: &racepb.ClientMessage_JoinRoom{JoinRoom: &racepb.JoinRoom{Code: code}}})
	p.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetRoomState() != nil })
	return p
}

func (p *racer) send(t *testing.T, m *racepb.ClientMessage) {
	t.Helper()
	m.ProtocolVersion = game.ProtocolVersion
	data, err := proto.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.conn.Write(t.Context(), websocket.MessageBinary, data); err != nil {
		t.Fatalf("send: %v", err)
	}
}

func (p *racer) waitFor(t *testing.T, wanted func(*racepb.ServerMessage) bool) *racepb.ServerMessage {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	for {
		_, data, err := p.conn.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		m := &racepb.ServerMessage{}
		if err := proto.Unmarshal(data, m); err != nil {
			t.Fatal(err)
		}
		if m.GetError() != nil {
			t.Fatalf("the server sent an error: %v", m.GetError())
		}
		if wanted(m) {
			return m
		}
	}
}

func (p *racer) typeTheRace(t *testing.T, gapMs int64) {
	t.Helper()
	countdown := p.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetCountdown() != nil }).GetCountdown()
	batch := &racepb.KeystrokeBatch{RaceId: countdown.GetRaceId()}
	for _, k := range typePerfectly(countdown.GetText(), gapMs) {
		batch.Keystrokes = append(batch.Keystrokes, &racepb.Keystroke{Key: k.Key, T: uint32(k.T)})
	}
	finish := batch.Keystrokes[len(batch.Keystrokes)-1].GetT()
	time.Sleep(time.Until(time.UnixMilli(countdown.GetStartAt() + int64(finish))))
	p.send(t, &racepb.ClientMessage{Body: &racepb.ClientMessage_KeystrokeBatch{KeystrokeBatch: batch}})
}

func TestRenamingShowsInTheRoom(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	host, friend := newGuest(t, srv), newGuest(t, srv)
	code := createRoom(t, srv, host).Code
	watcher := enterRoom(t, srv, host, code)
	enterRoom(t, srv, friend, code)
	watcher.waitFor(t, func(m *racepb.ServerMessage) bool { return len(m.GetRoomState().GetMembers()) == 2 })

	rename := func(nickname string) *http.Response {
		body := strings.NewReader(`{"nickname":"` + nickname + `"}`)
		return doWith(t, friend, http.MethodPatch, srv.URL+"/v1/me", http.Header{"Content-Type": {"application/json"}}, body)
	}
	wantError(t, rename("no spaces"), http.StatusBadRequest, apigen.ErrorCodeInvalidNickname)
	if res := rename("Typist_1"); res.StatusCode != http.StatusOK {
		t.Fatalf("rename: status %d, want 200", res.StatusCode)
	}

	state := watcher.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetRoomState() != nil }).GetRoomState()
	if got := state.GetMembers()[1].GetNickname(); got != "Typist_1" {
		t.Errorf("the host sees %q, want Typist_1", got)
	}
}

func TestTheRoomShowsRanks(t *testing.T) {
	t.Parallel()
	srv, _, pool := newTestAPI(t, withAccounts(newFakeAccounts("ann", "bob")))
	annClient, bobClient := newAccount(t, srv, "ann", "Ann"), newAccount(t, srv, "bob", "Bob")
	setRaces(t, pool, me(t, srv, annClient).ID, 1049.6, 10, 4)
	setRaces(t, pool, me(t, srv, bobClient).ID, 1300, 9, 4)
	guest := newGuest(t, srv)

	code := createRoom(t, srv, annClient).Code
	watcher := enterRoom(t, srv, annClient, code)
	enterRoom(t, srv, bobClient, code)
	enterRoom(t, srv, guest, code)
	room := watcher.waitFor(t, func(m *racepb.ServerMessage) bool { return len(m.GetRoomState().GetMembers()) == 3 }).GetRoomState()

	for i, want := range []struct {
		who    string
		title  racepb.RaceTitle
		rating int32
		guest  bool
	}{
		{"an account with 10 rated races", racepb.RaceTitle_RACE_TITLE_WORDSMITH, 1050, false},
		{"an account with 9 rated races", racepb.RaceTitle_RACE_TITLE_UNSPECIFIED, 0, false},
		{"a guest", racepb.RaceTitle_RACE_TITLE_UNSPECIFIED, 0, true},
	} {
		if got := room.GetMembers()[i]; got.GetTitle() != want.title || got.GetRating() != want.rating || got.GetGuest() != want.guest {
			t.Errorf("%s shows %v, want %+v", want.who, got, want)
		}
	}
}

func TestRaceOverTheAPI(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	seedText(t, st)
	gameCfg := game.DefaultConfig()
	gameCfg.Countdown = 200 * time.Millisecond
	srv := newGameServer(t, st, testConfig, gameCfg)

	host, friend := newGuest(t, srv), newGuest(t, srv)
	code := createRoom(t, srv, host).Code
	racers := []*racer{enterRoom(t, srv, friend, code), enterRoom(t, srv, host, code)}
	room := decode[apigen.Room](t, do(t, srv, http.MethodGet, "/v1/rooms/"+code, nil, nil))
	if room.Players != 2 {
		t.Errorf("the room has %d players, want 2", room.Players)
	}

	racers[1].send(t, &racepb.ClientMessage{Body: &racepb.ClientMessage_Ready{Ready: &racepb.Ready{}}})
	gaps := []int64{60, 65}
	for i, p := range racers {
		p.typeTheRace(t, gaps[i])
	}

	for i, p := range racers {
		placings := p.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetRaceResults() != nil }).GetRaceResults().GetPlacings()
		me := decode[apigen.Player](t, doWith(t, p.client, http.MethodGet, srv.URL+"/v1/me", nil, nil))
		if len(placings) != 2 || placings[i].GetPlayerId() != me.ID.String() || placings[i].GetNickname() != me.Nickname {
			t.Errorf("placings %v, want %s in place %d of 2", placings, me.Nickname, i+1)
		}
		history := decode[apigen.ResultList](t, doWith(t, p.client, http.MethodGet, srv.URL+"/v1/me/results", nil, nil)).Results
		if len(history) != 1 || history[0].Mode != apigen.ResultModeRace || history[0].DurationMs != 18*gaps[i] {
			t.Errorf("history %+v, want one race that took %dms", history, 18*gaps[i])
		}
	}
	var races, participants int
	err := pool.QueryRow(t.Context(), "SELECT (SELECT count(*) FROM races), (SELECT count(*) FROM race_participants)").Scan(&races, &participants)
	if err != nil || races != 1 || participants != 2 {
		t.Errorf("%d races and %d participants saved (err %v), want 1 and 2", races, participants, err)
	}
}

func agreeToBeAGhost(t *testing.T, srv *httptest.Server, client *http.Client) {
	t.Helper()
	asJSON := http.Header{"Content-Type": {"application/json"}}
	res := doWith(t, client, http.MethodPatch, srv.URL+"/v1/me", asJSON, strings.NewReader(`{"ghostConsent":true}`))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("agree to be a ghost: status %d, want 200", res.StatusCode)
	}
}

func TestRaceAgainstAGhostOverTheAPI(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	seedText(t, st)
	gameCfg := game.DefaultConfig()
	gameCfg.Countdown = 200 * time.Millisecond
	srv := newGameServer(t, st, testConfig, gameCfg)

	recorder := newGuest(t, srv)
	agreeToBeAGhost(t, srv, recorder)
	recording := submitOK(t, srv, recorder, "run-1", typePerfectly(sampleText, 100))

	host := newGuest(t, srv)
	p := enterRoom(t, srv, host, createRoom(t, srv, host).Code)
	p.send(t, &racepb.ClientMessage{Body: &racepb.ClientMessage_Ready{Ready: &racepb.Ready{WithGhosts: true}}})
	p.typeTheRace(t, 65)

	placings := p.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetRaceResults() != nil }).GetRaceResults().GetPlacings()
	if len(placings) != 2 || placings[0].GetGhost() || !placings[1].GetGhost() || placings[1].GetDurationMs() != 600+18*100 {
		t.Errorf("placings %v, want the host and then a ghost that took 2400ms", placings)
	}
	history := decode[apigen.ResultList](t, doWith(t, host, http.MethodGet, srv.URL+"/v1/me/results", nil, nil)).Results
	if len(history) != 1 || !history[0].VsGhosts {
		t.Errorf("history %+v, want one race against ghosts", history)
	}
	var source string
	err := pool.QueryRow(t.Context(), "SELECT ghost_result_id FROM race_participants WHERE is_ghost AND position = 2").Scan(&source)
	if err != nil || source != recording.ID.String() {
		t.Errorf("the ghost came from %q (err %v), want %s", source, err, recording.ID)
	}
}

func TestQuickRaceOverTheAPI(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	seedText(t, st)
	gameCfg := game.DefaultConfig()
	gameCfg.QuickRaceWait = 500 * time.Millisecond
	gameCfg.Countdown = 200 * time.Millisecond
	srv := newGameServer(t, st, testConfig, gameCfg)

	ghostly, private := newGuest(t, srv), newGuest(t, srv)
	agreeToBeAGhost(t, srv, ghostly)
	first, second := quickRace(t, srv, ghostly), quickRace(t, srv, private)
	if first.Code != second.Code {
		t.Fatalf("two visitors were sent to %s and %s, want the same race", first.Code, second.Code)
	}
	racers := []*racer{enterRoom(t, srv, ghostly, first.Code), enterRoom(t, srv, private, second.Code)}
	gaps := []int64{60, 65}
	for i, p := range racers {
		p.typeTheRace(t, gaps[i])
	}
	for i, p := range racers {
		placings := p.waitFor(t, func(m *racepb.ServerMessage) bool { return m.GetRaceResults() != nil }).GetRaceResults().GetPlacings()
		if len(placings) != 2 || placings[i].GetDurationMs() != uint32(18*gaps[i]) {
			t.Errorf("placings %v, want two racers, number %d in %dms", placings, i+1, 18*gaps[i])
		}
	}

	var kind string
	var ghosts int
	err := pool.QueryRow(t.Context(), "SELECT (SELECT kind FROM races), (SELECT count(*) FROM ghost_pool)").Scan(&kind, &ghosts)
	if err != nil || kind != "public" || ghosts != 1 {
		t.Errorf("saved a %q race that gave %d ghosts (err %v), want a public one and 1 ghost: only one racer agreed", kind, ghosts, err)
	}
}
