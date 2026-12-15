package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func envFrom(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	cfg, err := loadConfig(envFrom(map[string]string{"DATABASE_URL": "postgres://db"}))
	want := config{databaseURL: "postgres://db", addr: ":8080", webOrigin: "http://localhost:3000", logLevel: slog.LevelInfo}
	if err != nil || cfg != want {
		t.Errorf("defaults: got %+v, %v; want %+v", cfg, err, want)
	}

	cfg, err = loadConfig(envFrom(map[string]string{
		"DATABASE_URL":  "postgres://db",
		"ADDR":          "localhost:9000",
		"WEB_ORIGIN":    "https://combatkeys.com",
		"COOKIE_DOMAIN": "combatkeys.com",
		"LOG_LEVEL":     "debug",
	}))
	want = config{databaseURL: "postgres://db", addr: "localhost:9000", webOrigin: "https://combatkeys.com", cookieDomain: "combatkeys.com", logLevel: slog.LevelDebug}
	if err != nil || cfg != want {
		t.Errorf("all set: got %+v, %v; want %+v", cfg, err, want)
	}

	if _, err := loadConfig(envFrom(nil)); err == nil {
		t.Error("no DATABASE_URL: want an error")
	}
	if _, err := loadConfig(envFrom(map[string]string{"DATABASE_URL": "postgres://db", "LOG_LEVEL": "loud"})); err == nil {
		t.Error("LOG_LEVEL=loud: want an error")
	}
}

func TestRunServesUntilCanceled(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	addr := freeAddr(t)
	env := envFrom(map[string]string{
		"DATABASE_URL":  pool.Config().ConnString(),
		"ADDR":          addr,
		"COOKIE_DOMAIN": "combatkeys.com",
	})

	ctx, cancel := context.WithCancel(t.Context())
	var logs bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- run(ctx, env, &logs) }()

	waitForOK(t, "http://"+addr+"/readyz")
	wantCookieDomain(t, "http://"+addr+"/v1/session", "combatkeys.com")
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return after the context was canceled")
	}
	for _, msg := range []string{`"msg":"listening"`, `"msg":"request"`, `"msg":"stopped"`} {
		if !strings.Contains(logs.String(), msg) {
			t.Errorf("logs have no %s line:\n%s", msg, logs.String())
		}
	}
}

func TestRunLetsARaceFinishBeforeStopping(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	texts, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.New(pool).SyncTexts(t.Context(), texts); err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	env := envFrom(map[string]string{"DATABASE_URL": pool.Config().ConnString(), "ADDR": addr})

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- run(ctx, env, io.Discard) }()
	base := "http://" + addr
	waitForOK(t, base+"/readyz")

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar}
	post(t, client, base+"/v1/session", http.StatusCreated)
	var room struct{ Code string }
	if err := json.NewDecoder(post(t, client, base+"/v1/rooms", http.StatusCreated).Body).Decode(&room); err != nil {
		t.Fatal(err)
	}
	conn, _, err := websocket.Dial(t.Context(), "ws://"+addr+"/v1/ws", &websocket.DialOptions{
		HTTPClient: client,
		HTTPHeader: http.Header{"Origin": {"http://localhost:3000"}},
	})
	if err != nil {
		t.Fatalf("open the socket: %v", err)
	}
	defer func() { _ = conn.CloseNow() }()
	send(t, conn, &racepb.ClientMessage{Body: &racepb.ClientMessage_Hello{Hello: &racepb.Hello{}}})
	send(t, conn, &racepb.ClientMessage{Body: &racepb.ClientMessage_JoinRoom{JoinRoom: &racepb.JoinRoom{Code: room.Code}}})
	send(t, conn, &racepb.ClientMessage{Body: &racepb.ClientMessage_Ready{Ready: &racepb.Ready{}}})
	waitFor(t, conn, func(m *racepb.ServerMessage) bool { return m.GetCountdown() != nil })

	cancel()
	waitForStatus(t, base+"/readyz", http.StatusServiceUnavailable)
	select {
	case err := <-done:
		t.Fatalf("run returned %v during the race", err)
	default:
	}
	waitFor(t, conn, func(m *racepb.ServerMessage) bool {
		return m.GetRoomState().GetPhase() == racepb.RacePhase_RACE_PHASE_RACING
	})
	send(t, conn, &racepb.ClientMessage{Body: &racepb.ClientMessage_Leave{Leave: &racepb.Leave{}}})

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return after the race")
	}
	var races int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM races").Scan(&races); err != nil || races != 1 {
		t.Errorf("%d races saved (%v), want 1", races, err)
	}
}

func post(t *testing.T, client *http.Client, url string, want int) *http.Response {
	t.Helper()
	res, err := client.Post(url, "", nil)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	if res.StatusCode != want {
		t.Fatalf("POST %s: status %d, want %d", url, res.StatusCode, want)
	}
	return res
}

func send(t *testing.T, conn *websocket.Conn, m *racepb.ClientMessage) {
	t.Helper()
	m.ProtocolVersion = game.ProtocolVersion
	data, err := proto.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Write(t.Context(), websocket.MessageBinary, data); err != nil {
		t.Fatalf("send: %v", err)
	}
}

func waitFor(t *testing.T, conn *websocket.Conn, wanted func(*racepb.ServerMessage) bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		m := &racepb.ServerMessage{}
		if err := proto.Unmarshal(data, m); err != nil {
			t.Fatal(err)
		}
		if wanted(m) {
			return
		}
	}
}

func waitForStatus(t *testing.T, url string, want int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		res, err := http.Get(url)
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == want {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s never answered %d", url, want)
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find a free port: %v", err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatalf("free the port: %v", err)
	}
	return addr
}

func waitForOK(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		res, err := http.Get(url)
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s never answered 200", url)
}

func wantCookieDomain(t *testing.T, url, domain string) {
	t.Helper()
	res, err := http.Post(url, "", nil)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	_ = res.Body.Close()
	for _, c := range res.Cookies() {
		if c.Domain == domain {
			return
		}
	}
	t.Errorf("POST %s: no cookie with Domain=%s in %v", url, domain, res.Header.Values("Set-Cookie"))
}
