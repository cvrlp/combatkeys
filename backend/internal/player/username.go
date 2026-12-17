package player

import (
	"errors"
	"regexp"
)

var (
	ErrInvalidUsername = errors.New("username must be 3-16 letters, digits, _ . or -, and can't start with a dot")
	ErrNameNotAllowed  = errors.New("that name isn't allowed")
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]{2,15}$`)

func ValidateUsername(name string) error {
	if !usernamePattern.MatchString(name) {
		return ErrInvalidUsername
	}
	if Blocked(name) {
		return ErrNameNotAllowed
	}
	return nil
}
