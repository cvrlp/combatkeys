package engine

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidText = errors.New("invalid text")

func ValidateText(text string) error {
	if text == "" {
		return fmt.Errorf("%w: empty", ErrInvalidText)
	}
	for i := range len(text) {
		if c := text[i]; !printable(c) {
			return fmt.Errorf("%w: byte 0x%02x at index %d is not printable ASCII", ErrInvalidText, c, i)
		}
	}
	if text[0] == ' ' || text[len(text)-1] == ' ' {
		return fmt.Errorf("%w: starts or ends with a space", ErrInvalidText)
	}
	if i := strings.Index(text, "  "); i >= 0 {
		return fmt.Errorf("%w: two spaces in a row at index %d", ErrInvalidText, i)
	}
	return nil
}

func printable(c byte) bool {
	return c >= 0x20 && c <= 0x7e
}
