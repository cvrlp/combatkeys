package api_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

var roomCodePattern = regexp.MustCompile(`^[2-9A-HJKMNP-Z]{6}$`)

func createRoom(t *testing.T, srv *httptest.Server, client *http.Client) apigen.Room {
	t.Helper()
	res := doWith(t, client, http.MethodPost, srv.URL+"/v1/rooms", nil, nil)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /v1/rooms: status %d, want 201", res.StatusCode)
	}
	return decode[apigen.Room](t, res)
}

func TestCreateAndGetRoom(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	room := createRoom(t, srv, newGuest(t, srv))
	if !roomCodePattern.MatchString(room.Code) || room.Players != 0 || room.MaxPlayers != 8 || room.Host != nil {
		t.Errorf("created %+v, want a 6-character code, 0 players, room for 8 and no host yet", room)
	}

	for _, code := range []string{room.Code, strings.ToLower(room.Code)} {
		res := do(t, srv, http.MethodGet, "/v1/rooms/"+code, nil, nil)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET /v1/rooms/%s: status %d, want 200", code, res.StatusCode)
		}
		if got := decode[apigen.Room](t, res); got != room {
			t.Errorf("GET /v1/rooms/%s = %+v, want %+v", code, got, room)
		}
	}
	for _, code := range []string{"nope", "ZZZZZZ", "K7M2Q%2F"} {
		wantError(t, do(t, srv, http.MethodGet, "/v1/rooms/"+code, nil, nil), http.StatusNotFound, apigen.ErrorCodeRoomNotFound)
	}
}

func TestTheRoomNamesItsHost(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	host := newGuest(t, srv)
	code := createRoom(t, srv, host).Code
	enterRoom(t, srv, host, code)

	room := decode[apigen.Room](t, do(t, srv, http.MethodGet, "/v1/rooms/"+code, nil, nil))
	if name := me(t, srv, host).Nickname; room.Host == nil || *room.Host != name || room.Players != 1 {
		t.Errorf("GET /v1/rooms/%s = %+v, want 1 player and the host %q", code, room, name)
	}
}

func TestCreateRoomNeedsASession(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	wantError(t, do(t, srv, http.MethodPost, "/v1/rooms", nil, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}

func TestCreateRoomWhenTheServerIsFull(t *testing.T) {
	t.Parallel()
	gameCfg := game.DefaultConfig()
	gameCfg.MaxRooms = 1
	srv := newGameServer(t, store.New(storetest.NewDB(t)), testConfig, gameCfg)
	client := newGuest(t, srv)
	createRoom(t, srv, client)
	wantError(t, doWith(t, client, http.MethodPost, srv.URL+"/v1/rooms", nil, nil), http.StatusServiceUnavailable, apigen.ErrorCodeServerFull)
}

func quickRace(t *testing.T, srv *httptest.Server, client *http.Client) apigen.Room {
	t.Helper()
	res := doWith(t, client, http.MethodPost, srv.URL+"/v1/quick-race", nil, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("POST /v1/quick-race: status %d, want 200", res.StatusCode)
	}
	return decode[apigen.Room](t, res)
}

func TestAQuickRaceHasNoPage(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	room := quickRace(t, srv, newGuest(t, srv))
	if !roomCodePattern.MatchString(room.Code) || room.Players != 0 || room.MaxPlayers != 4 {
		t.Errorf("found %+v, want a 6-character code, 0 players and room for 4", room)
	}
	wantError(t, do(t, srv, http.MethodGet, "/v1/rooms/"+room.Code, nil, nil), http.StatusNotFound, apigen.ErrorCodeRoomNotFound)
}

func TestQuickRaceNeedsASession(t *testing.T) {
	t.Parallel()
	srv, _, _ := newTestAPI(t, testConfig)
	wantError(t, do(t, srv, http.MethodPost, "/v1/quick-race", nil, nil), http.StatusUnauthorized, apigen.ErrorCodeNoSession)
}

func TestQuickRaceWhenTheServerIsFull(t *testing.T) {
	t.Parallel()
	gameCfg := game.DefaultConfig()
	gameCfg.MaxRooms = 1
	srv := newGameServer(t, store.New(storetest.NewDB(t)), testConfig, gameCfg)
	client := newGuest(t, srv)
	createRoom(t, srv, client)
	wantError(t, doWith(t, client, http.MethodPost, srv.URL+"/v1/quick-race", nil, nil), http.StatusServiceUnavailable, apigen.ErrorCodeServerFull)
}

func TestNoNewRacesDuringADrain(t *testing.T) {
	t.Parallel()
	srv := newDrainedAPI(t)
	client := newGuest(t, srv)
	for _, path := range []string{"/v1/rooms", "/v1/quick-race"} {
		wantError(t, doWith(t, client, http.MethodPost, srv.URL+path, nil, nil), http.StatusServiceUnavailable, apigen.ErrorCodeServerRestarting)
	}
}
