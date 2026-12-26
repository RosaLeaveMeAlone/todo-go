package domain

import "errors"

// Errors that describe business rule violations, not technical failures.
var (
	ErrEmailTaken = errors.New("email is already registered")
)
