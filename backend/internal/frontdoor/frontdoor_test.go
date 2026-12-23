package frontdoor_test

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/cvrlp/combatkeys/backend/internal/frontdoor"
	"github.com/cvrlp/combatkeys/backend/internal/player"
)

func open(t *testing.T, api, site, firebase http.Handler, logs io.Writer) *httptest.Server {
	t.Helper()
	door := httptest.NewServer(frontdoor.New(api, frontdoor.Config{
		Site:         serve(t, site),
		FirebaseAuth: serve(t, firebase),
		Visitor:      func(*http.Request) string { return "the visitor" },
	}, slog.New(slog.NewJSONHandler(logs, nil))))
	t.Cleanup(door.Close)
	return door
}

func serve(t *testing.T, h http.Handler) *url.URL {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return parse(t, srv.URL)
}

func parse(t *testing.T, address string) *url.URL {
	t.Helper()
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func says(name string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = io.WriteString(w, name+" "+r.Method+" "+r.URL.RequestURI()+" "+string(body))
	})
}

func do(t *testing.T, method, address, body string, header http.Header) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if header != nil {
		req.Header = header
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	answer, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(answer)
}

func TestEachPathReachesItsPlace(t *testing.T) {
	t.Parallel()
	door := open(t, says("api"), says("site"), says("firebase"), io.Discard)
	tests := []struct{ method, path, place string }{
		{"GET", "/v1/me", "api"},
		{"PATCH", "/v1/me?a=1&b=two%20words", "api"},
		{"GET", "/healthz", "api"},
		{"GET", "/readyz", "api"},
		{"GET", "/__/auth/handler?state=a%2Fb", "firebase"},
		{"POST", "/__/auth/handler", "firebase"},
		{"GET", "/__/firebase/init.json", "firebase"},
		{"GET", "/", "site"},
		{"GET", "/user/Ann?tab=races&x=%26", "site"},
		{"POST", "/user/Ann", "site"},
		{"GET", "/a%2Fb//c/", "site"},
		{"GET", "/_next/static/a.js", "site"},
		{"GET", "/v1", "site"},
		{"GET", "/v10/me", "site"},
		{"GET", "/healthz/more", "site"},
		{"GET", "/__/other", "site"},
	}
	for _, test := range tests {
		body := ""
		if test.method != http.MethodGet {
			body = "sent"
		}
		_, got := do(t, test.method, door.URL+test.path, body, nil)
		if want := test.place + " " + test.method + " " + test.path + " " + body; got != want {
			t.Errorf("%s %s: got %q, want %q", test.method, test.path, got, want)
		}
	}
}

func TestASocketReachesTheAPI(t *testing.T) {
	t.Parallel()
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = conn.CloseNow() }()
		kind, message, err := conn.Read(r.Context())
		if err == nil {
			err = conn.Write(r.Context(), kind, message)
		}
		if err != nil {
			t.Error(err)
		}
	})
	door := open(t, echo, says("site"), says("firebase"), io.Discard)
	conn, _, err := websocket.Dial(t.Context(), door.URL+"/v1/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()
	if err := conn.Write(t.Context(), websocket.MessageBinary, []byte("ready")); err != nil {
		t.Fatal(err)
	}
	if _, got, err := conn.Read(t.Context()); err != nil || string(got) != "ready" {
		t.Errorf("read %q, %v; want the same message back", got, err)
	}
}

func TestWhatTheOthersAreTold(t *testing.T) {
	t.Parallel()
	seen := make(chan *http.Request, 1)
	record := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen <- r })
	door := open(t, record, record, record, io.Discard)
	doorHost := parse(t, door.URL).Host
	sent := func() http.Header {
		return http.Header{
			"Cookie":    {"mode=time-60; " + player.SessionCookie + "=secret; theme=\"a b\"", player.SessionCookie + "=again"},
			"X-Visitor": {"forged", "twice"},
		}
	}

	do(t, http.MethodGet, door.URL+"/", "", sent())
	site := <-seen
	if got := strings.Join(site.Header["Cookie"], "|"); got != `mode=time-60; theme="a b"` {
		t.Errorf("the site got the cookies %q, want all but the session", got)
	}
	if got := strings.Join(site.Header["X-Visitor"], "|"); got != "the visitor" {
		t.Errorf("the site got X-Visitor %q, want only the real one", got)
	}
	if site.Host == doorHost {
		t.Errorf("the site was asked for %q, want its own name", site.Host)
	}

	do(t, http.MethodGet, door.URL+"/__/auth/handler", "", sent())
	firebase := <-seen
	if got := strings.Join(firebase.Header["Cookie"], "|"); strings.Contains(got, player.SessionCookie) {
		t.Errorf("Firebase got the cookies %q, want no session", got)
	}
	if firebase.Host == doorHost {
		t.Errorf("Firebase was asked for %q, want its own name", firebase.Host)
	}

	do(t, http.MethodGet, door.URL+"/v1/me", "", sent())
	api := <-seen
	if cookie, err := api.Cookie(player.SessionCookie); err != nil || cookie.Value != "secret" {
		t.Errorf("the API got the session %v, %v; want it untouched", cookie, err)
	}
	if api.Host != doorHost {
		t.Errorf("the API was asked for %q, want %q", api.Host, doorHost)
	}
}

func TestAnswersComeBackUnchanged(t *testing.T) {
	t.Parallel()
	site := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "/user/Ann")
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.WriteHeader(http.StatusTemporaryRedirect)
	})
	door := open(t, says("api"), site, says("firebase"), io.Discard)
	res, _ := do(t, http.MethodGet, door.URL+"/user/ann", "", nil)
	if res.StatusCode != http.StatusTemporaryRedirect || res.Header.Get("Location") != "/user/Ann" || res.Header.Get("Cache-Control") != "public, max-age=60" {
		t.Errorf("got %d with %v, want the site's own answer", res.StatusCode, res.Header)
	}
}

func TestAPageArrivesPieceByPiece(t *testing.T) {
	t.Parallel()
	readFirst := make(chan struct{})
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "first\n")
		_ = http.NewResponseController(w).Flush()
		select {
		case <-readFirst:
			_, _ = io.WriteString(w, "second\n")
		case <-r.Context().Done():
		}
	})
	door := open(t, says("api"), site, says("firebase"), io.Discard)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, door.URL+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("nothing arrived before the page was complete: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	page := bufio.NewReader(res.Body)
	if line, err := page.ReadString('\n'); err != nil || line != "first\n" {
		t.Fatalf("got %q, %v before the page was complete, want the first piece", line, err)
	}
	close(readFirst)
	if line, err := page.ReadString('\n'); err != nil || line != "second\n" {
		t.Errorf("got %q, %v, want the second piece", line, err)
	}
}

func TestAnUnreachableSite(t *testing.T) {
	t.Parallel()
	gone := httptest.NewServer(nil)
	address := parse(t, gone.URL)
	gone.Close()
	var logs bytes.Buffer
	door := httptest.NewServer(frontdoor.New(says("api"), frontdoor.Config{
		Site:         address,
		FirebaseAuth: address,
		Visitor:      func(*http.Request) string { return "the visitor" },
	}, slog.New(slog.NewJSONHandler(&logs, nil))))
	defer door.Close()

	for _, path := range []string{"/?private=yes", "/__/auth/handler"} {
		res, page := do(t, http.MethodGet, door.URL+path, "", nil)
		if res.StatusCode != http.StatusBadGateway || !strings.Contains(page, "CombatKeys can't be reached right now. Try again in a minute.") {
			t.Errorf("%s: got %d %q, want 502 and a page that says to try again", path, res.StatusCode, page)
		}
		if got := res.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("%s: Content-Type %q, want HTML", path, got)
		}
		if got := res.Header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control %q, want no-store", path, got)
		}
	}
	if _, got := do(t, http.MethodGet, door.URL+"/v1/me", "", nil); got != "api GET /v1/me " {
		t.Errorf("the API answered %q while the site was away", got)
	}
	door.Close()
	if !strings.Contains(logs.String(), `"level":"ERROR"`) || strings.Contains(logs.String(), "private") {
		t.Errorf("want an error in the log, without the query:\n%s", logs.String())
	}
}

func TestAVisitorWhoLeavesIsNotAnError(t *testing.T) {
	t.Parallel()
	for name, begin := range map[string]func(http.ResponseWriter){
		"before the page starts":  func(http.ResponseWriter) {},
		"in the middle of a page": func(w http.ResponseWriter) { _ = http.NewResponseController(w).Flush() },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			asked := make(chan struct{})
			site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				begin(w)
				close(asked)
				<-r.Context().Done()
			})
			var logs bytes.Buffer
			door := open(t, says("api"), site, says("firebase"), &logs)
			ctx, leave := context.WithCancel(t.Context())
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, door.URL+"/", nil)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() {
				defer close(done)
				res, err := http.DefaultClient.Do(req)
				if err == nil {
					_, _ = io.Copy(io.Discard, res.Body)
					_ = res.Body.Close()
				}
			}()
			<-asked
			leave()
			<-done
			door.Close()
			if strings.Contains(logs.String(), `"level":"ERROR"`) {
				t.Errorf("leaving was logged as an error:\n%s", logs.String())
			}
		})
	}
}
