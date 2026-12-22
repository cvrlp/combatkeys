package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/game/racepb"
	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/store"
	"github.com/cvrlp/combatkeys/backend/internal/store/storetest"
)

func TestMain(m *testing.M) {
	if err := os.Setenv("FIREBASE_AUTH_EMULATOR_HOST", accountEnv["FIREBASE_AUTH_EMULATOR_HOST"]); err != nil {
		panic(err)
	}
	m.Run()
}

func TestRunServesUntilCanceled(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	addr := freeAddr(t)
	env := envFrom(accountEnv, map[string]string{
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
	for _, msg := range []string{`"msg":"using the Firebase Auth Emulator`, `"msg":"listening"`, `"msg":"request"`, `"msg":"stopped"`} {
		if !strings.Contains(logs.String(), msg) {
			t.Errorf("logs have no %s line:\n%s", msg, logs.String())
		}
	}
}

func TestRunDeletesOldKeystrokes(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	length := 60
	_, tokenHash := player.NewSessionToken()
	p, err := st.CreateGuest(t.Context(), "Guest", tokenHash, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.SaveResult(t.Context(), store.NewResult{
		PlayerID: p.ID, Mode: "time", TestLength: &length, Words: []string{"old"}, IdempotencyKey: "old",
		RulesVersion: engine.WordsRulesVersion, Events: []engine.Keystroke{{Key: "o", T: 0}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE keystrokes SET created_at = now() - interval '181 days'"); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, envFrom(accountEnv, map[string]string{"DATABASE_URL": pool.Config().ConnString(), "ADDR": freeAddr(t)}), io.Discard)
	}()
	deadline := time.Now().Add(15 * time.Second)
	for left := 1; left != 0; time.Sleep(50 * time.Millisecond) {
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM keystrokes").Scan(&left); err != nil {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatal("the server left the old keystrokes in place")
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("run: %v", err)
	}
}

func TestRunNeedsTheDatabase(t *testing.T) {
	t.Parallel()
	env := envFrom(accountEnv, map[string]string{
		"DATABASE_URL": "postgres://nobody@" + freeAddr(t) + "/nothing?sslmode=disable",
		"ADDR":         freeAddr(t),
	})
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	var logs bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- run(ctx, env, &logs) }()

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "reach the database") {
			t.Errorf("err = %v, want one that says it can't reach the database", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run kept waiting after its context ended")
	}
	if strings.Contains(logs.String(), `"msg":"listening"`) {
		t.Errorf("the server listened without a database:\n%s", logs.String())
	}
}

func TestRunWaitsForALateDatabase(t *testing.T) {
	t.Parallel()
	db := storetest.NewDB(t).Config().ConnConfig
	late := freeAddr(t)
	addr := freeAddr(t)
	url := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable", db.User, db.Password, late, db.Database)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, envFrom(accountEnv, map[string]string{"DATABASE_URL": url, "ADDR": addr}), io.Discard)
	}()

	select {
	case err := <-done:
		t.Fatalf("run gave up on the database at once: %v", err)
	case <-time.After(time.Second):
	}
	if conn, err := net.Dial("tcp", addr); err == nil {
		_ = conn.Close()
		t.Error("the server listened before the database answered")
	}
	forward(t, late, fmt.Sprintf("%s:%d", db.Host, db.Port))
	waitForOK(t, "http://"+addr+"/readyz")
	cancel()
	if err := <-done; err != nil {
		t.Errorf("run: %v", err)
	}
}

func forward(t *testing.T, from, to string) {
	t.Helper()
	ln, err := net.Listen("tcp", from)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			out, err := net.Dial("tcp", to)
			if err != nil {
				_ = in.Close()
				continue
			}
			go func() { _, _ = io.Copy(out, in); _ = out.Close() }()
			go func() { _, _ = io.Copy(in, out); _ = in.Close() }()
		}
	}()
}

func TestRunServesTheSiteFromTheSameAddress(t *testing.T) {
	t.Parallel()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, "%s for a visitor: %t", r.URL.Path, r.Header.Get("X-Visitor") != "")
	}))
	defer site.Close()
	pool := storetest.NewDB(t)
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, envFrom(accountEnv, map[string]string{
			"DATABASE_URL":         pool.Config().ConnString(),
			"ADDR":                 addr,
			"SITE_URL":             site.URL,
			"FIREBASE_AUTH_ORIGIN": site.URL,
		}), io.Discard)
	}()
	waitForOK(t, "http://"+addr+"/readyz")

	res, err := http.Get("http://" + addr + "/privacy")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	page, err := io.ReadAll(res.Body)
	if err != nil || string(page) != "/privacy for a visitor: true" {
		t.Errorf("got %q, %v; want the site's page", page, err)
	}
	cancel()
	if err := <-done; err != nil {
		t.Errorf("run: %v", err)
	}
}

func TestRunLimitsTheVisitorAndNotTheSite(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	addr := freeAddr(t)
	base := "http://" + addr
	fetch := func(path, address, visitor string) (int, error) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+path, nil)
		if err != nil {
			return 0, err
		}
		req.Header.Set("Fly-Client-IP", address)
		if visitor != "" {
			req.Header.Set("X-Visitor", visitor)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, err
		}
		return res.StatusCode, res.Body.Close()
	}
	const vercel = "76.76.21.21"
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status, err := fetch("/v1/words?mode=time&length=60", vercel, r.Header.Get("X-Visitor"))
		if err != nil {
			t.Error(err)
			status = http.StatusBadGateway
		}
		w.WriteHeader(status)
	}))
	defer site.Close()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	var logs bytes.Buffer
	go func() {
		done <- run(ctx, envFrom(accountEnv, map[string]string{
			"DATABASE_URL":         pool.Config().ConnString(),
			"ADDR":                 addr,
			"SITE_URL":             site.URL,
			"FIREBASE_AUTH_ORIGIN": site.URL,
			"CLIENT_IP_HEADER":     "Fly-Client-IP",
			"VISITOR_KEY":          strings.Repeat("k", 32),
		}), &logs)
	}()
	waitForOK(t, base+"/readyz")

	for i := range 200 {
		if status, err := fetch("/", fmt.Sprintf("203.0.113.%d", i), ""); err != nil || status != http.StatusOK {
			t.Fatalf("visitor %d got %d, %v; want a page", i, status, err)
		}
	}
	refused := 0
	for range 200 {
		status, err := fetch("/", "198.51.100.1", "forged")
		if err != nil {
			t.Fatal(err)
		}
		if status == http.StatusTooManyRequests {
			refused++
		}
	}
	if refused == 0 {
		t.Error("one visitor loaded 200 pages at once without a refusal")
	}
	if status, err := fetch("/", "203.0.113.1", ""); err != nil || status != http.StatusOK {
		t.Errorf("after one visitor's flood another got %d, %v; want a page", status, err)
	}
	cancel()
	if err := <-done; err != nil {
		t.Errorf("run: %v", err)
	}
	for _, address := range []string{"203.0.113.", "198.51.100.1", vercel} {
		if strings.Contains(logs.String(), address) {
			t.Errorf("the log has the address %s", address)
		}
	}
}

func TestRunStopsWhenItCannotListen(t *testing.T) {
	t.Parallel()
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = taken.Close() }()
	env := envFrom(accountEnv, map[string]string{
		"DATABASE_URL": storetest.NewDB(t).Config().ConnString(),
		"ADDR":         taken.Addr().String(),
	})

	done := make(chan error, 1)
	go func() { done <- run(t.Context(), env, io.Discard) }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("run on a taken address returned no error")
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run hangs when it can't listen")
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
	env := envFrom(accountEnv, map[string]string{"DATABASE_URL": pool.Config().ConnString(), "ADDR": addr})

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

func TestRunSignsOutABannedRacerWhileStopping(t *testing.T) {
	t.Parallel()
	pool := storetest.NewDB(t)
	st := store.New(pool)
	texts, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SyncTexts(t.Context(), texts); err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	env := envFrom(accountEnv, map[string]string{"DATABASE_URL": pool.Config().ConnString(), "ADDR": addr})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- run(ctx, env, io.Discard) }()
	base := "http://" + addr
	waitForOK(t, base+"/readyz")

	first := waitForListener(t, pool, 0)
	if _, err := pool.Exec(t.Context(), "SELECT pg_terminate_backend($1)", first); err != nil {
		t.Fatal(err)
	}
	waitForListener(t, pool, first)

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	guest := &http.Client{Jar: jar}
	post(t, guest, base+"/v1/session", http.StatusCreated)
	var room struct{ Code string }
	if err := json.NewDecoder(post(t, guest, base+"/v1/rooms", http.StatusCreated).Body).Decode(&room); err != nil {
		t.Fatal(err)
	}
	enter := func(client *http.Client, header http.Header) *websocket.Conn {
		t.Helper()
		header.Set("Origin", "http://localhost:3000")
		conn, _, err := websocket.Dial(t.Context(), "ws://"+addr+"/v1/ws", &websocket.DialOptions{HTTPClient: client, HTTPHeader: header})
		if err != nil {
			t.Fatalf("open the socket: %v", err)
		}
		t.Cleanup(func() { _ = conn.CloseNow() })
		send(t, conn, &racepb.ClientMessage{Body: &racepb.ClientMessage_Hello{Hello: &racepb.Hello{}}})
		send(t, conn, &racepb.ClientMessage{Body: &racepb.ClientMessage_JoinRoom{JoinRoom: &racepb.JoinRoom{Code: room.Code}}})
		return conn
	}
	members := func(n int) func(*racepb.ServerMessage) bool {
		return func(m *racepb.ServerMessage) bool {
			return m.GetRoomState() != nil && len(m.GetRoomState().GetMembers()) == n
		}
	}
	guestConn := enter(guest, http.Header{})
	annConn := enter(http.DefaultClient, http.Header{"Cookie": {player.SessionCookie + "=" + signedUp(t, st, "Ann")}})
	waitFor(t, guestConn, members(2))
	send(t, guestConn, &racepb.ClientMessage{Body: &racepb.ClientMessage_Ready{Ready: &racepb.Ready{}}})
	waitFor(t, annConn, func(m *racepb.ServerMessage) bool { return m.GetCountdown() != nil })

	cancel()
	waitForStatus(t, base+"/readyz", http.StatusServiceUnavailable)
	if _, err := st.BanAccount(t.Context(), "Ann", time.Now()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, annConn, func(m *racepb.ServerMessage) bool {
		return m.GetError().GetCode() == racepb.ErrorCode_ERROR_CODE_SIGNED_OUT
	})
	waitFor(t, guestConn, func(m *racepb.ServerMessage) bool {
		return m.GetRoomState().GetPhase() == racepb.RacePhase_RACE_PHASE_RACING
	})
	send(t, guestConn, &racepb.ClientMessage{Body: &racepb.ClientMessage_Leave{Leave: &racepb.Leave{}}})

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("run: %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return after the race")
	}
	var racers int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM race_participants").Scan(&racers); err != nil || racers != 2 {
		t.Errorf("the race was saved with %d racers (%v), want both", racers, err)
	}
}

func signedUp(t *testing.T, st *store.Store, name string) (token string) {
	t.Helper()
	_, guestHash := player.NewSessionToken()
	token, hash := player.NewSessionToken()
	expires := time.Now().Add(time.Hour)
	p, err := st.CreateGuest(t.Context(), name, guestHash, expires)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.CreateAccount(t.Context(), p.ID, store.NewAccount{FirebaseUID: "uid-" + name, Username: name, TokenHash: hash, ExpiresAt: expires, SignedUpAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func waitForListener(t *testing.T, pool *pgxpool.Pool, gone int32) int32 {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		var pid int32
		err := pool.QueryRow(t.Context(), "SELECT COALESCE(max(pid), 0) FROM pg_stat_activity WHERE datname = current_database() AND query ILIKE 'listen %' AND state = 'idle' AND pid <> $1", gone).Scan(&pid)
		if err != nil {
			t.Fatal(err)
		}
		if pid != 0 {
			return pid
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the server never listened for sign-outs")
	return 0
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
