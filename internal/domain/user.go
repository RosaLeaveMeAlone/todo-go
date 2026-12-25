// Package domain holds the entities and business rules of the application.
package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

// Errors returned when a User cannot be built.
var (
	ErrEmptyEmail        = errors.New("email is required")
	ErrInvalidEmail      = errors.New("email format is not valid")
	ErrEmptyPasswordHash = errors.New("password hash is required")
	ErrEmptyName         = errors.New("name is required")
)

// User is someone who can sign in and own tasks.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUser builds a valid User, or fails. It takes an already hashed password:
// the domain does not know how hashing is done.
//
// ID and the timestamps are left empty on purpose; the database fills them in.
func NewUser(email, passwordHash, name string) (*User, error) {
	email = NormalizeEmail(email)
	if email == "" {
		return nil, ErrEmptyEmail
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return nil, ErrInvalidEmail
	}

	if passwordHash == "" {
		return nil, ErrEmptyPasswordHash
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrEmptyName
	}

	return &User{
		Email:        email,
		PasswordHash: passwordHash,
		Name:         name,
	}, nil
}

// NormalizeEmail trims and lowercases an address so two spellings of the same
// email are never stored twice.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
