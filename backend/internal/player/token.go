package player

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"
)

const SessionCookie = "ck_session"

const SessionLifetime = 365 * 24 * time.Hour

const tokenBytes = 32

func NewSessionToken() (token string, hash []byte) {
	b := make([]byte, tokenBytes)
	rand.Read(b)
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token)
}

func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
