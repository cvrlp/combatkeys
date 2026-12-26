package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

const (
	senderName  = "CombatKeys"
	sendTimeout = 10 * time.Second
)

type Sender struct {
	settings Settings
	host     string
	timeout  time.Duration
	roots    *x509.CertPool
}

func NewSender(s Settings) *Sender {
	host, _, _ := net.SplitHostPort(s.Address)
	return &Sender{settings: s, host: host, timeout: sendTimeout}
}

func (s *Sender) Send(ctx context.Context, m Message) error {
	if !ValidAddress(m.To) {
		return errors.New("send an email: the address isn't valid")
	}
	data, err := s.encode(m, time.Now())
	if err != nil {
		return fmt.Errorf("write an email: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.settings.Address)
	if err != nil {
		return fmt.Errorf("reach the mail server: %w", err)
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return refused("greet", err)
	}
	if canEncrypt, _ := client.Extension("STARTTLS"); canEncrypt {
		if err := client.StartTLS(&tls.Config{ServerName: s.host, RootCAs: s.roots}); err != nil {
			return refused("encrypt", err)
		}
	}
	if err := client.Auth(smtp.PlainAuth("", s.settings.Username, s.settings.Password, s.host)); err != nil {
		return refused("sign in", err)
	}
	if err := client.Mail(s.settings.Username); err != nil {
		return refused("name the sender", err)
	}
	if err := client.Rcpt(m.To); err != nil {
		return refused("name the recipient", err)
	}
	body, err := client.Data()
	if err != nil {
		return refused("start the email", err)
	}
	if _, err := body.Write(data); err != nil {
		return refused("send the email", err)
	}
	if err := body.Close(); err != nil {
		return refused("finish the email", err)
	}
	_ = client.Quit()
	return nil
}

func refused(step string, err error) error {
	if answer, ok := errors.AsType[*textproto.Error](err); ok {
		return fmt.Errorf("mail server, %s: it answered %d", step, answer.Code)
	}
	return fmt.Errorf("mail server, %s: %w", step, err)
}

func (s *Sender) encode(m Message, now time.Time) ([]byte, error) {
	var parts bytes.Buffer
	w := multipart.NewWriter(&parts)
	for _, part := range []struct{ kind, body string }{
		{"text/plain; charset=utf-8", m.Text},
		{"text/html; charset=utf-8", m.HTML},
	} {
		section, err := w.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.kind},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, err
		}
		encoded := quotedprintable.NewWriter(section)
		if _, err := io.WriteString(encoded, part.body); err != nil {
			return nil, err
		}
		if err := encoded.Close(); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	from := netmail.Address{Name: senderName, Address: s.settings.Username}
	to := netmail.Address{Address: m.To}
	_, domain, _ := strings.Cut(s.settings.Username, "@")
	var data bytes.Buffer
	for _, header := range [][2]string{
		{"From", from.String()},
		{"To", to.String()},
		{"Subject", mime.QEncoding.Encode("utf-8", m.Subject)},
		{"Date", now.Format(time.RFC1123Z)},
		{"Message-ID", "<" + rand.Text() + "@" + domain + ">"},
		{"MIME-Version", "1.0"},
		{"Auto-Submitted", "auto-generated"},
		{"Content-Type", mime.FormatMediaType("multipart/alternative", map[string]string{"boundary": w.Boundary()})},
	} {
		fmt.Fprintf(&data, "%s: %s\r\n", header[0], header[1])
	}
	data.WriteString("\r\n")
	data.Write(parts.Bytes())
	return data.Bytes(), nil
}
