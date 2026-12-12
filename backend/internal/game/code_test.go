package game_test

import (
	"strings"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/game"
)

func TestNewRoomCode(t *testing.T) {
	seen := map[rune]bool{}
	for range 1000 {
		code := game.NewRoomCode()
		if normalized, ok := game.NormalizeCode(code); !ok || normalized != code {
			t.Fatalf("NormalizeCode(%q) = %q, %v; want a new code to be valid already", code, normalized, ok)
		}
		for _, c := range code {
			seen[c] = true
		}
	}
	for _, c := range "23456789ABCDEFGHJKMNPQRSTUVWXYZ" {
		if !seen[c] {
			t.Errorf("1000 codes never used %q", c)
		}
	}
	for _, c := range "01ILO" {
		if seen[c] {
			t.Errorf("a code used %q, which is easy to misread", c)
		}
	}
}

func TestNormalizeCode(t *testing.T) {
	for _, code := range []string{"K7M2QX", "k7m2qx", "K7m2Qx"} {
		if got, ok := game.NormalizeCode(code); !ok || got != "K7M2QX" {
			t.Errorf("NormalizeCode(%q) = %q, %v; want K7M2QX, true", code, got, ok)
		}
	}
	for _, code := range []string{"", "K7M2Q", "K7M2QXX", "K0M2QX", "K7M2Q!", "K7M2Qé", strings.Repeat("K", 1000)} {
		if got, ok := game.NormalizeCode(code); ok || got != "" {
			t.Errorf("NormalizeCode(%q) = %q, %v; want it rejected", code, got, ok)
		}
	}
}
