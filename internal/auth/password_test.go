package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if err := VerifyPassword("correct horse battery staple", hash); err != nil {
		t.Fatalf("the right password should verify: %v", err)
	}

	if err := VerifyPassword("something else", hash); !errors.Is(err, ErrMismatchedPassword) {
		t.Fatalf("err = %v, want ErrMismatchedPassword", err)
	}
}

func TestSaltIsRandom(t *testing.T) {
	first, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	second, err := HashPassword("same-password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if first == second {
		t.Fatal("hashing the same password twice must not produce the same hash")
	}

	if err := VerifyPassword("same-password", first); err != nil {
		t.Fatalf("first hash should verify: %v", err)
	}

	if err := VerifyPassword("same-password", second); err != nil {
		t.Fatalf("second hash should verify: %v", err)
	}
}

func TestHashFormat(t *testing.T) {
	hash, err := HashPassword("x")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("unexpected format: %s", hash)
	}

	if parts := len(strings.Split(hash, "$")); parts != 6 {
		t.Fatalf("parts = %d, want 6", parts)
	}
}

func TestMalformedHashes(t *testing.T) {
	cases := map[string]string{
		"empty":             "",
		"no dollar signs":   "not-a-hash",
		"other algorithm":   "$bcrypt$v=19$m=19456,t=2,p=1$c2FsdA$aGFzaA",
		"missing section":   "$argon2id$v=19$m=19456,t=2,p=1$c2FsdA",
		"unreadable params": "$argon2id$v=19$lots-of-memory$c2FsdA$aGFzaA",
		"invalid base64":    "$argon2id$v=19$m=19456,t=2,p=1$!!!!$aGFzaA",
	}

	for name, hash := range cases {
		t.Run(name, func(t *testing.T) {
			if err := VerifyPassword("x", hash); !errors.Is(err, ErrInvalidHashFormat) {
				t.Fatalf("err = %v, want ErrInvalidHashFormat", err)
			}
		})
	}
}

func TestVersionMismatch(t *testing.T) {
	hash := "$argon2id$v=16$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaA"

	if err := VerifyPassword("x", hash); !errors.Is(err, ErrIncompatibleArgon) {
		t.Fatalf("err = %v, want ErrIncompatibleArgon", err)
	}
}

// Parameters travel inside the hash, so changing the constants must not turn
// an existing hash into a format error: it stays a plain mismatch.
func TestParametersComeFromTheHash(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	tampered := strings.Replace(hash, "m=19456,t=2,p=1", "m=12288,t=3,p=1", 1)

	if err := VerifyPassword("secret", tampered); !errors.Is(err, ErrMismatchedPassword) {
		t.Fatalf("err = %v, want ErrMismatchedPassword", err)
	}
}
