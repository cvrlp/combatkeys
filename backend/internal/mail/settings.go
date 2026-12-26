package mail

import (
	"errors"
	"fmt"
	"net"
	netmail "net/mail"
	"strings"
)

const longestAddress = 254

type Settings struct {
	Address  string
	Username string
	Password string
}

func LoadSettings(getenv func(string) string) (Settings, error) {
	s := Settings{
		Address:  getenv("SMTP_ADDRESS"),
		Username: getenv("SMTP_USERNAME"),
		Password: getenv("SMTP_PASSWORD"),
	}
	if s.Password == "" {
		return Settings{}, nil
	}
	if host, port, err := net.SplitHostPort(s.Address); err != nil || host == "" || port == "" {
		return Settings{}, fmt.Errorf("SMTP_ADDRESS must be a host and a port like smtp.example.com:587, not %q", s.Address)
	}
	if !ValidAddress(s.Username) {
		return Settings{}, errors.New("SMTP_USERNAME must be an email address, because emails are sent from it")
	}
	return s, nil
}

func ValidAddress(address string) bool {
	if len(address) > longestAddress || strings.ContainsFunc(address, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return false
	}
	parsed, err := netmail.ParseAddress(address)
	if err != nil || parsed.Address != address {
		return false
	}
	_, domain, _ := strings.Cut(address, "@")
	return strings.Contains(domain, ".")
}
