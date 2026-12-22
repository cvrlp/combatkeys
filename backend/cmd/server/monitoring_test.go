package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

type fakeTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (f *fakeTransport) Configure(sentry.ClientOptions)        {}
func (f *fakeTransport) Flush(time.Duration) bool              { return true }
func (f *fakeTransport) FlushWithContext(context.Context) bool { return true }
func (f *fakeTransport) Close()                                {}
func (f *fakeTransport) SendEvent(e *sentry.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, e)
}

func (f *fakeTransport) sent() []*sentry.Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*sentry.Event(nil), f.events...)
}

const testDSN = "https://public@o1.ingest.sentry.io/2"

func TestErrorsGoToSentry(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	transport := &fakeTransport{}
	logger, flush, err := newLogger(&out, slog.LevelInfo, sentry.ClientOptions{Dsn: testDSN, Transport: transport, Release: "v1"})
	if err != nil {
		t.Fatalf("newLogger: %v", err)
	}

	room := logger.With("room", "ABCD")
	room.Info("a racer joined")
	room.Warn("a racer is slow")
	room.WithGroup("race").With("id", 7).Error("could not save the race", "err", errors.New("database is down"), "try", 2)
	flush()

	events := transport.sent()
	if len(events) != 1 {
		t.Fatalf("sent %d events, want 1", len(events))
	}
	e := events[0]
	if e.Message != "could not save the race" || e.Level != sentry.LevelError || e.Release != "v1" {
		t.Errorf("event message %q, level %q, release %q", e.Message, e.Level, e.Release)
	}
	if len(e.Exception) != 1 || e.Exception[0].Value != "database is down" {
		t.Errorf("event exception %+v, want the error", e.Exception)
	}
	log := e.Contexts["log"]
	if log["room"] != "ABCD" || log["race.id"] != "7" || log["race.try"] != "2" || !strings.Contains(log["source"].(string), "TestErrorsGoToSentry") {
		t.Errorf("event log context %v, want room, race.id, race.try and the source", log)
	}
	if _, ok := log["race.err"]; ok {
		t.Errorf("the error is in the context too: %v", log)
	}
	if e.Request != nil || !e.User.IsEmpty() {
		t.Errorf("event request %+v and user %+v, want neither", e.Request, e.User)
	}
	if lines := strings.Count(out.String(), "\n"); lines != 3 {
		t.Errorf("wrote %d JSON lines, want 3:\n%s", lines, out.String())
	}
}

func TestTheSameErrorIsSentOnceAMinute(t *testing.T) {
	t.Parallel()
	transport := &fakeTransport{}
	logger, flush, err := newLogger(&bytes.Buffer{}, slog.LevelInfo, sentry.ClientOptions{Dsn: testDSN, Transport: transport})
	if err != nil {
		t.Fatalf("newLogger: %v", err)
	}
	start := time.Now()
	logAt := func(after time.Duration, msg string) {
		if err := logger.Handler().Handle(t.Context(), slog.NewRecord(start.Add(after), slog.LevelError, msg, 0)); err != nil {
			t.Fatalf("Handle: %v", err)
		}
	}

	logAt(0, "stopped hearing about bans; trying again")
	logAt(time.Second, "stopped hearing about bans; trying again")
	logAt(2*time.Second, "a room crashed")
	logAt(59*time.Second, "stopped hearing about bans; trying again")
	logAt(61*time.Second, "stopped hearing about bans; trying again")
	flush()

	var got []string
	for _, e := range transport.sent() {
		got = append(got, e.Message)
	}
	want := []string{"stopped hearing about bans; trying again", "a room crashed", "stopped hearing about bans; trying again"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("sent %q, want %q", got, want)
	}
}

func TestNoSentryWithoutADSN(t *testing.T) {
	t.Setenv("SENTRY_DSN", testDSN)
	var out bytes.Buffer
	transport := &fakeTransport{}
	logger, flush, err := newLogger(&out, slog.LevelWarn, sentry.ClientOptions{Transport: transport})
	if err != nil {
		t.Fatalf("newLogger: %v", err)
	}

	logger.Info("hidden")
	logger.Error("it broke")
	flush()

	if got := transport.sent(); len(got) != 0 {
		t.Errorf("sent %d events without a DSN, want none", len(got))
	}
	if _, ok := logger.Handler().(*slog.JSONHandler); !ok {
		t.Errorf("handler %T, want the plain JSON handler", logger.Handler())
	}
	if lines := strings.Count(out.String(), "\n"); lines != 1 || !strings.Contains(out.String(), `"msg":"it broke"`) {
		t.Errorf("output %q, want only the error", out.String())
	}
}
