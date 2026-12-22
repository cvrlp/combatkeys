package frontdoor

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/cvrlp/combatkeys/backend/internal/player"
	"github.com/cvrlp/combatkeys/backend/internal/visitor"
)

const (
	answerTimeout = 30 * time.Second
	pingAfter     = 15 * time.Second
)

const unreachablePage = `<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>CombatKeys</title>
<body style="margin:0;min-height:100vh;display:grid;place-items:center;background:#0c0c0c;color:#d3c2c3;font-family:Ubuntu,sans-serif;text-align:center">
<p style="padding:1rem">CombatKeys can't be reached right now. Try again in a minute.</p>
</html>
`

type Config struct {
	Site         *url.URL
	FirebaseAuth *url.URL
	Visitor      func(*http.Request) string
}

func New(api http.Handler, cfg Config, log *slog.Logger) http.Handler {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = answerTimeout
	transport.HTTP2 = &http.HTTP2Config{SendPingTimeout: pingAfter}

	site := proxy(cfg.Site, transport, log.With("target", "site"), func(r *httputil.ProxyRequest) {
		r.Out.Header.Set(visitor.Header, cfg.Visitor(r.In))
	})
	firebase := proxy(cfg.FirebaseAuth, transport, log.With("target", "firebase"), func(r *httputil.ProxyRequest) {
		r.Out.Header.Del(visitor.Header)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := r.URL.Path; {
		case strings.HasPrefix(path, "/v1/"), path == "/healthz", path == "/readyz":
			api.ServeHTTP(w, r)
		case strings.HasPrefix(path, "/__/auth/"), strings.HasPrefix(path, "/__/firebase/"):
			firebase.ServeHTTP(w, r)
		default:
			site.ServeHTTP(w, r)
		}
	})
}

func proxy(target *url.URL, transport http.RoundTripper, log *slog.Logger, prepare func(*httputil.ProxyRequest)) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			removeSession(r.Out.Header)
			prepare(r)
		},
		Transport: transport,
		ErrorLog:  slog.NewLogLogger(log.Handler(), slog.LevelWarn),
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(r.Context().Err(), context.Canceled) {
				return
			}
			log.ErrorContext(r.Context(), "a page couldn't be fetched", "error", err)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = io.WriteString(w, unreachablePage)
		},
	}
}

func removeSession(h http.Header) {
	var kept []string
	for _, line := range h["Cookie"] {
		for part := range strings.SplitSeq(line, ";") {
			part = strings.TrimSpace(part)
			name, _, _ := strings.Cut(part, "=")
			if part != "" && strings.TrimSpace(name) != player.SessionCookie {
				kept = append(kept, part)
			}
		}
	}
	if len(kept) == 0 {
		h.Del("Cookie")
		return
	}
	h.Set("Cookie", strings.Join(kept, "; "))
}
