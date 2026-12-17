package captcha

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrFailed = errors.New("the bot check failed")

const siteverifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

type Turnstile struct {
	secret  string
	url     string
	timeout time.Duration
	client  *http.Client
}

func NewTurnstile(secret string) *Turnstile {
	return &Turnstile{secret: secret, url: siteverifyURL, timeout: 5 * time.Second, client: &http.Client{}}
}

func (t *Turnstile) Check(ctx context.Context, token string) error {
	if token == "" {
		return ErrFailed
	}
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	form := url.Values{"secret": {t.secret}, "response": {token}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("bot check request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("bot check: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("bot check: status %d", res.StatusCode)
	}
	var answer struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&answer); err != nil {
		return fmt.Errorf("bot check answer: %w", err)
	}
	if !answer.Success {
		return fmt.Errorf("%w: %s", ErrFailed, strings.Join(answer.ErrorCodes, ", "))
	}
	return nil
}
