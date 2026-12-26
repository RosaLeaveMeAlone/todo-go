package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// resetTokenBytes is the amount of randomness behind a reset token. 32 bytes is
// 256 bits: guessing one is not something an attacker can attempt.
const resetTokenBytes = 32

// NewResetToken returns a token to hand to the user and the hash to store.
//
// The plain token must never be written to the database: if the table leaks,
// stored hashes alone cannot be turned back into working tokens.
func NewResetToken() (token, hash string, err error) {
	raw := make([]byte, resetTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generating reset token: %w", err)
	}

	// URL-safe without padding, because the token travels in a link.
	token = base64.RawURLEncoding.EncodeToString(raw)

	return token, HashResetToken(token), nil
}

// HashResetToken hashes a token the same way every time, so it can be looked up
// with a plain WHERE clause.
//
// SHA-256 rather than argon2, and the reason is worth remembering: argon2 salts
// every call, so the same token would hash differently each time and could not
// be found by an indexed lookup. A slow hash is also pointless here. Passwords
// need one because humans pick them from a small space; this input is 256 bits
// of randomness, where brute force is not on the table.
func HashResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
