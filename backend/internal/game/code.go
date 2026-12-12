package game

import (
	"crypto/rand"
	"strings"
)

const CodeLength = 6

const codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

func NewRoomCode() string {
	code := make([]byte, 0, CodeLength)
	random := make([]byte, 1)
	for len(code) < CodeLength {
		rand.Read(random)
		if i := int(random[0] % 32); i < len(codeAlphabet) {
			code = append(code, codeAlphabet[i])
		}
	}
	return string(code)
}

func NormalizeCode(code string) (string, bool) {
	code = strings.ToUpper(code)
	if len(code) != CodeLength {
		return "", false
	}
	for _, c := range code {
		if !strings.ContainsRune(codeAlphabet, c) {
			return "", false
		}
	}
	return code, true
}
