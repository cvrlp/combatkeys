package main

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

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
		"DATABASE_URL": "postgres://db",
		"ADDR":         "localhost:9000",
		"WEB_ORIGIN":   "https://combatkeys.com",
		"LOG_LEVEL":    "debug",
	}))
	want = config{databaseURL: "postgres://db", addr: "localhost:9000", webOrigin: "https://combatkeys.com", logLevel: slog.LevelDebug}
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
	env := envFrom(map[string]string{"DATABASE_URL": pool.Config().ConnString(), "ADDR": addr})

	ctx, cancel := context.WithCancel(t.Context())
	var logs bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- run(ctx, env, &logs) }()

	waitForOK(t, "http://"+addr+"/readyz")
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
