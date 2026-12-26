// Package auth provides the cryptographic primitives the application needs.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

// Errors returned when a password cannot be hashed or verified.
var (
	ErrMismatchedPassword = errors.New("password does not match the hash")
	ErrInvalidHashFormat  = errors.New("password hash is not in the expected format")
	ErrIncompatibleArgon  = errors.New("password hash uses a different argon2 version")
)

// Parameters recommended by OWASP for argon2id.
//
// Memory is consumed per concurrent hash, so raising it multiplies with
// traffic: 19 MiB with 25 simultaneous sign-ups is already 475 MiB.
const (
	argonMemory      = 19456 // KiB
	argonIterations  = 2
	argonParallelism = 1
	argonSaltLength  = 16 // bytes
	argonKeyLength   = 32 // bytes
)

type argonParams struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
}

// HashPassword derives an argon2id hash and returns it in PHC string format,
// which carries the parameters and the salt next to the digest.
func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}

	digest := argon2.IDKey([]byte(password), salt,
		argonIterations, argonMemory, argonParallelism, argonKeyLength)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonIterations, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(digest),
	), nil
}

// VerifyPassword reports whether password produced encodedHash. It re-derives
// the digest using the parameters stored inside the hash, so hashes created
// with older settings keep working after the constants above change.
func VerifyPassword(password, encodedHash string) error {
	params, salt, digest, err := parseHash(encodedHash)
	if err != nil {
		return err
	}

	keyLength, err := toUint32(len(digest))
	if err != nil {
		return ErrInvalidHashFormat
	}

	candidate := argon2.IDKey([]byte(password), salt,
		params.iterations, params.memory, params.parallelism, keyLength)

	if subtle.ConstantTimeCompare(digest, candidate) != 1 {
		return ErrMismatchedPassword
	}

	return nil
}

func parseHash(encodedHash string) (argonParams, []byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return argonParams{}, nil, nil, ErrInvalidHashFormat
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return argonParams{}, nil, nil, ErrInvalidHashFormat
	}

	if version != argon2.Version {
		return argonParams{}, nil, nil, ErrIncompatibleArgon
	}

	var params argonParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d",
		&params.memory, &params.iterations, &params.parallelism); err != nil {
		return argonParams{}, nil, nil, ErrInvalidHashFormat
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil {
		return argonParams{}, nil, nil, ErrInvalidHashFormat
	}

	digest, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil {
		return argonParams{}, nil, nil, ErrInvalidHashFormat
	}

	return params, salt, digest, nil
}

func toUint32(n int) (uint32, error) {
	if n < 0 || n > math.MaxUint32 {
		return 0, fmt.Errorf("value %d does not fit in uint32", n)
	}

	return uint32(n), nil
}

// decoyHash is a real hash of a value nobody can log in with. It is built once,
// the first time it is needed.
var decoyHash = sync.OnceValue(func() string {
	hash, err := HashPassword("this password belongs to no one")
	if err != nil {
		// HashPassword only fails when the system runs out of entropy, which
		// would break every sign-up too.
		return ""
	}

	return hash
})

// BurnTime does the same work VerifyPassword does, and throws the result away.
//
// Login must call it when the email is unknown. Otherwise answering "no such
// user" is ~60 ms faster than answering "wrong password", and that gap alone
// tells an attacker which addresses are registered.
func BurnTime() {
	_ = VerifyPassword("any password", decoyHash())
}
