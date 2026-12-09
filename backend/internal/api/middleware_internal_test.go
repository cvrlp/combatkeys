package api

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
)

func serveWithLogs(t *testing.T, h http.Handler, req *http.Request) (*httptest.ResponseRecorder, []map[string]any, string) {
	t.Helper()
	var logs bytes.Buffer
	rec := httptest.NewRecorder()
	withMiddleware(h, Config{}, slog.New(slog.NewJSONHandler(&logs, nil))).ServeHTTP(rec, req)

	var lines []map[string]any
	for line := range bytes.Lines(logs.Bytes()) {
		var fields map[string]any
		if err := json.Unmarshal(line, &fields); err != nil {
			t.Fatalf("log line %q is not JSON: %v", line, err)
		}
		lines = append(lines, fields)
	}
	return rec, lines, logs.String()
}

func TestRequestLog(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/v1/texts/random?exclude=abc", nil)
	req.Header.Set("Cookie", "ck_session=secret-token")
	teapot := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	rec, lines, raw := serveWithLogs(t, teapot, req)

	if len(lines) != 1 {
		t.Fatalf("got %d log lines, want 1:\n%s", len(lines), raw)
	}
	want := map[string]any{
		"msg":        "request",
		"method":     "GET",
		"path":       "/v1/texts/random",
		"status":     float64(http.StatusTeapot),
		"request_id": rec.Header().Get("X-Request-Id"),
	}
	for key, value := range want {
		if lines[0][key] != value {
			t.Errorf("log %s = %v, want %v", key, lines[0][key], value)
		}
	}
	if _, ok := lines[0]["duration_ms"].(float64); !ok {
		t.Errorf("log duration_ms = %v, want a number", lines[0]["duration_ms"])
	}
	if strings.Contains(raw, "secret-token") {
		t.Errorf("the log contains the session cookie:\n%s", raw)
	}
}

func TestPanicRecovery(t *testing.T) {
	t.Parallel()
	boom := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })

	rec, lines, raw := serveWithLogs(t, boom, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", rec.Code)
	}
	var body apigen.Error
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Code != apigen.ErrorCodeInternal {
		t.Fatalf("body %s, want an internal error", rec.Body)
	}
	id := rec.Header().Get("X-Request-Id")
	if len(lines) != 2 {
		t.Fatalf("got %d log lines, want a panic line and a request line:\n%s", len(lines), raw)
	}
	if lines[0]["msg"] != "panic" || lines[0]["panic"] != "boom" || lines[0]["stack"] == "" || lines[0]["request_id"] != id {
		t.Errorf("panic line %v, want the panic value, a stack and request id %s", lines[0], id)
	}
	if lines[1]["msg"] != "request" || lines[1]["status"] != float64(http.StatusInternalServerError) || lines[1]["request_id"] != id {
		t.Errorf("request line %v, want status 500 and request id %s", lines[1], id)
	}
}
