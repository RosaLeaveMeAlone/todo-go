package domain

import "errors"

// Errors that describe business rule violations, not technical failures.
var (
	ErrEmailTaken = errors.New("email is already registered")

	// ErrInvalidCredentials covers both an unknown email and a wrong password.
	// Telling them apart would let anyone discover which addresses are
	// registered.
	ErrInvalidCredentials = errors.New("email or password is incorrect")

	ErrUserNotFound = errors.New("user not found")

	// ErrInvalidResetToken covers unknown, expired and already spent tokens.
	// Telling them apart would help someone probing stolen links.
	ErrInvalidResetToken = errors.New("password reset token is invalid or has expired")
)
