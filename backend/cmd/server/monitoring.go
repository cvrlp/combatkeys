package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
)

const (
	sentryFlushTimeout = 2 * time.Second
	sentryRepeatGap    = time.Minute
)

func newLogger(stdout io.Writer, level slog.Level, opts sentry.ClientOptions) (*slog.Logger, func(), error) {
	output := slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: level})
	if opts.Dsn == "" {
		return slog.New(output), func() {}, nil
	}
	client, err := sentry.NewClient(opts)
	if err != nil {
		return nil, nil, fmt.Errorf("start Sentry: %w", err)
	}
	reports := &sentryHandler{
		hub:  sentry.NewHub(client, sentry.NewScope()),
		last: &lastSent{at: map[string]time.Time{}},
	}
	flush := func() { client.Flush(sentryFlushTimeout) }
	return slog.New(slog.NewMultiHandler(output, reports)), flush, nil
}

type lastSent struct {
	mu sync.Mutex
	at map[string]time.Time
}

func (l *lastSent) due(msg string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if last, ok := l.at[msg]; ok && now.Sub(last) < sentryRepeatGap {
		return false
	}
	l.at[msg] = now
	return true
}

type sentryHandler struct {
	hub    *sentry.Hub
	last   *lastSent
	attrs  []slog.Attr
	prefix string
}

func (h *sentryHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelError
}

func (h *sentryHandler) Handle(_ context.Context, r slog.Record) error {
	if !h.last.due(r.Message, r.Time) {
		return nil
	}
	event := sentry.NewEvent()
	event.Level = sentry.LevelError
	event.Message = r.Message
	event.Timestamp = r.Time
	fields := sentry.Context{}
	add := func(prefix string, a slog.Attr) {
		if err, ok := a.Value.Resolve().Any().(error); ok && len(event.Exception) == 0 {
			event.SetException(err, 10)
			return
		}
		fields[prefix+a.Key] = a.Value.Resolve().String()
	}
	for _, a := range h.attrs {
		add("", a)
	}
	r.Attrs(func(a slog.Attr) bool {
		add(h.prefix, a)
		return true
	})
	if r.PC != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{r.PC}).Next()
		fields["source"] = fmt.Sprintf("%s:%d", frame.Function, frame.Line)
	}
	event.Contexts["log"] = fields
	h.hub.CaptureEvent(event)
	return nil
}

func (h *sentryHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.attrs = append([]slog.Attr(nil), h.attrs...)
	for _, a := range attrs {
		a.Key = h.prefix + a.Key
		next.attrs = append(next.attrs, a)
	}
	return &next
}

func (h *sentryHandler) WithGroup(name string) slog.Handler {
	next := *h
	next.prefix = h.prefix + name + "."
	return &next
}
