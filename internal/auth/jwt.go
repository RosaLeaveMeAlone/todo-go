package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Errors returned when a token cannot be issued or trusted.
var (
	ErrWeakSecret   = errors.New("jwt secret must be at least 32 bytes long")
	ErrInvalidToken = errors.New("token is not valid")
)

// minSecretLength matches the output size of HMAC-SHA256: a shorter key adds no
// security.
const minSecretLength = 32

// JWTManager issues and verifies access tokens.
type JWTManager struct {
	secret   []byte
	duration time.Duration
}

// NewJWTManager fails when the secret is too short, so a weak deployment never
// starts.
func NewJWTManager(secret string, duration time.Duration) (*JWTManager, error) {
	if len(secret) < minSecretLength {
		return nil, ErrWeakSecret
	}

	return &JWTManager{secret: []byte(secret), duration: duration}, nil
}

// Generate returns a signed token whose subject is the user ID.
func (m *JWTManager) Generate(userID string) (string, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.duration)),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("signing token: %w", err)
	}

	return signed, nil
}

// Verify checks the signature and the expiry, and returns the user ID.
func (m *JWTManager) Verify(token string) (string, error) {
	parsed, err := jwt.ParseWithClaims(token, &jwt.RegisteredClaims{},
		func(t *jwt.Token) (any, error) {
			// Without this check an attacker could hand us a token signed with
			// "none", or an RS256 token whose public key is our secret.
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("%w: unexpected signing method %v", ErrInvalidToken, t.Header["alg"])
			}

			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrInvalidToken, err)
	}

	claims, ok := parsed.Claims.(*jwt.RegisteredClaims)
	if !ok || claims.Subject == "" {
		return "", ErrInvalidToken
	}

	return claims.Subject, nil
}

// Duration is how long the tokens this manager issues stay valid.
func (m *JWTManager) Duration() time.Duration {
	return m.duration
}
