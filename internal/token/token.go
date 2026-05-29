package token

import (
	"crypto/rand"
	"encoding/base64"
)

// New returns a URL-safe, unpredictable token (16 random bytes, ~22 chars).
func New() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand failure is unrecoverable
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
