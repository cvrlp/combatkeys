package mail

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/http/httptest"
	netmail "net/mail"
	"strings"
	"testing"
	"time"
)

type delivery struct {
	encrypted bool
	login     string
	from, to  string
	data      string
}

type fakeServer struct {
	address    string
	deliveries chan delivery
	cert       *tls.Certificate
	refuse     map[string]string
}

func startServer(t *testing.T, cert *tls.Certificate, refuse map[string]string) *fakeServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	s := &fakeServer{address: listener.Addr().String(), deliveries: make(chan delivery, 5), cert: cert, refuse: refuse}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.talk(conn)
		}
	}()
	return s
}

func (s *fakeServer) talk(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	var got delivery
	in := bufio.NewReader(conn)
	say := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }
	say("220 fake ESMTP")
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		verb, rest, _ := strings.Cut(line, " ")
		if answer, ok := s.refuse[verb]; ok {
			say(answer)
			continue
		}
		switch verb {
		case "EHLO":
			say("250-fake")
			if s.cert != nil && !got.encrypted {
				say("250-STARTTLS")
			}
			say("250 AUTH PLAIN")
		case "STARTTLS":
			say("220 go ahead")
			secure := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{*s.cert}})
			conn, in, got.encrypted = secure, bufio.NewReader(secure), true
		case "AUTH":
			decoded, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(rest, "PLAIN "))
			got.login = string(decoded)
			say("235 welcome")
		case "MAIL":
			got.from = rest
			say("250 ok")
		case "RCPT":
			got.to = rest
			say("250 ok")
		case "DATA":
			say("354 go ahead")
			var data strings.Builder
			for {
				line, err := in.ReadString('\n')
				if err != nil {
					return
				}
				if line == ".\r\n" {
					break
				}
				data.WriteString(strings.TrimPrefix(line, "."))
			}
			got.data = data.String()
			s.deliveries <- got
			say("250 queued")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("500 unknown command")
		}
	}
}

func testMessage() Message {
	return Message{To: "ann@example.com", Subject: "Hello", Text: "Plain words.\n", HTML: "<p>Page = words.</p>\n"}
}

func newTestSender(address string) *Sender {
	return NewSender(Settings{Address: address, Username: "support@example.com", Password: "app-password"})
}

func TestSend(t *testing.T) {
	t.Parallel()
	server := startServer(t, nil, nil)

	if err := newTestSender(server.address).Send(t.Context(), testMessage()); err != nil {
		t.Fatalf("Send: %v", err)
	}

	got := <-server.deliveries
	if got.login != "\x00support@example.com\x00app-password" {
		t.Errorf("signed in as %q", got.login)
	}
	if !strings.HasPrefix(got.from, "FROM:<support@example.com>") || !strings.HasPrefix(got.to, "TO:<ann@example.com>") {
		t.Errorf("envelope %q, %q", got.from, got.to)
	}
	message, err := netmail.ReadMessage(strings.NewReader(got.data))
	if err != nil {
		t.Fatalf("the message can't be read: %v", err)
	}
	for name, want := range map[string]string{
		"From":           `"CombatKeys" <support@example.com>`,
		"To":             "<ann@example.com>",
		"Subject":        "Hello",
		"MIME-Version":   "1.0",
		"Auto-Submitted": "auto-generated",
	} {
		if value := message.Header.Get(name); value != want {
			t.Errorf("%s is %q, want %q", name, value, want)
		}
	}
	if sent, err := message.Header.Date(); err != nil || time.Since(sent) > time.Minute {
		t.Errorf("Date is %q (%v), want now", message.Header.Get("Date"), err)
	}
	if id := message.Header.Get("Message-ID"); !strings.HasPrefix(id, "<") || !strings.HasSuffix(id, "@example.com>") || len(id) < 30 {
		t.Errorf("Message-ID is %q", id)
	}
	kind, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil || kind != "multipart/alternative" {
		t.Fatalf("Content-Type %q, %v", kind, err)
	}
	parts := multipart.NewReader(message.Body, params["boundary"])
	for _, want := range []struct{ kind, body string }{
		{"text/plain; charset=utf-8", "Plain words.\n"},
		{"text/html; charset=utf-8", "<p>Page = words.</p>\n"},
	} {
		part, err := parts.NextRawPart()
		if err != nil {
			t.Fatalf("%s part: %v", want.kind, err)
		}
		body, err := io.ReadAll(quotedprintable.NewReader(part))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.ReplaceAll(string(body), "\r\n", "\n"); part.Header.Get("Content-Type") != want.kind || got != want.body {
			t.Errorf("part %q: %q, want %q: %q", part.Header.Get("Content-Type"), got, want.kind, want.body)
		}
	}
	if _, err := parts.NextRawPart(); !errors.Is(err, io.EOF) {
		t.Errorf("after the two parts: %v, want the end", err)
	}
}

func TestSendEncryptsWhenTheServerCan(t *testing.T) {
	t.Parallel()
	https := httptest.NewUnstartedServer(nil)
	https.StartTLS()
	t.Cleanup(https.Close)
	server := startServer(t, &https.TLS.Certificates[0], nil)
	sender := newTestSender(server.address)
	sender.roots = x509.NewCertPool()
	sender.roots.AddCert(https.Certificate())

	if err := sender.Send(t.Context(), testMessage()); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got := <-server.deliveries; !got.encrypted || got.login == "" {
		t.Errorf("encrypted %t, login %q; want a login after STARTTLS", got.encrypted, got.login)
	}
}

func TestSendRefusesAnUnknownCertificate(t *testing.T) {
	t.Parallel()
	https := httptest.NewUnstartedServer(nil)
	https.StartTLS()
	t.Cleanup(https.Close)
	server := startServer(t, &https.TLS.Certificates[0], nil)

	if err := newTestSender(server.address).Send(t.Context(), testMessage()); err == nil {
		t.Error("Send trusted a certificate nobody signed")
	}
	if len(server.deliveries) != 0 {
		t.Error("the email was sent anyway")
	}
}

func TestSendNeverShowsThePasswordWithoutEncryption(t *testing.T) {
	t.Parallel()
	server := startServer(t, nil, nil)
	sender := newTestSender(server.address)
	sender.host = "smtp.example.com"

	if err := sender.Send(t.Context(), testMessage()); err == nil {
		t.Error("Send logged in to a distant server without encryption")
	}
	if len(server.deliveries) != 0 {
		t.Error("the email was sent anyway")
	}
}

func TestSendErrorsHideTheAddress(t *testing.T) {
	t.Parallel()
	for verb, answer := range map[string]string{
		"AUTH": "535 5.7.8 app-password for support@example.com was refused",
		"RCPT": "550 5.1.1 ann@example.com doesn't exist",
		"DATA": "552 5.7.0 the email to ann@example.com is blocked",
	} {
		server := startServer(t, nil, map[string]string{verb: answer})
		err := newTestSender(server.address).Send(t.Context(), testMessage())
		if err == nil {
			t.Errorf("%s refused: Send = nil, want an error", verb)
			continue
		}
		if !strings.Contains(err.Error(), answer[:3]) {
			t.Errorf("%s refused: %q doesn't have the server's number %s", verb, err, answer[:3])
		}
		if strings.Contains(err.Error(), "@") || strings.Contains(err.Error(), "app-password") {
			t.Errorf("%s refused: the error shows private data: %q", verb, err)
		}
	}
}

func TestSendGivesUpOnASilentServer(t *testing.T) {
	t.Parallel()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	sender := newTestSender(listener.Addr().String())
	if sender.timeout != 10*time.Second {
		t.Errorf("the time limit is %v, want 10s", sender.timeout)
	}
	sender.timeout = 200 * time.Millisecond

	start := time.Now()
	if err := sender.Send(t.Context(), testMessage()); err == nil {
		t.Error("Send = nil, want an error")
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("Send took %v to give up", took)
	}
}

func TestSendRefusesABadAddress(t *testing.T) {
	t.Parallel()
	server := startServer(t, nil, nil)
	message := testMessage()
	message.To = "ann@example.com\r\nBcc: bob@example.com"
	if err := newTestSender(server.address).Send(t.Context(), message); err == nil {
		t.Error("Send = nil, want an error")
	}
	if len(server.deliveries) != 0 {
		t.Error("the email was sent anyway")
	}
}
