package player_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"testing"

	"github.com/cvrlp/combatkeys/backend/internal/player"
)

func TestNewSessionToken(t *testing.T) {
	token, hash := player.NewSessionToken()

	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatalf("token %q is not unpadded base64url: %v", token, err)
	}
	if len(raw) != 32 {
		t.Errorf("token holds %d bytes, want 32", len(raw))
	}
	if !bytes.Equal(hash, player.HashToken(token)) {
		t.Error("hash is not HashToken(token)")
	}

	other, _ := player.NewSessionToken()
	if other == token {
		t.Error("two calls returned the same token")
	}
}

func TestHashTokenIsSHA256(t *testing.T) {
	got := hex.EncodeToString(player.HashToken("abc"))
	want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got != want {
		t.Errorf("HashToken(\"abc\") = %s, want %s", got, want)
	}
}
