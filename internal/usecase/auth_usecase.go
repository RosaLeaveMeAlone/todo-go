// Package usecase holds the application rules.
package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/RosaLeaveMeAlone/todo-app/internal/auth"
	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
)

// UserRepository is what this package needs from storage. It is declared here,
// next to the code that consumes it, not next to the code that implements it:
// that is what lets the database be swapped without touching these rules.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
}

// TokenIssuer signs the access tokens this package hands out.
type TokenIssuer interface {
	Generate(userID string) (string, error)
}

// AuthUseCase covers signing up and signing in.
type AuthUseCase struct {
	repo   UserRepository
	tokens TokenIssuer
}

// NewAuthUseCase creates an AuthUseCase.
func NewAuthUseCase(repo UserRepository, tokens TokenIssuer) *AuthUseCase {
	return &AuthUseCase{repo: repo, tokens: tokens}
}

// Register hashes the password, builds the entity and stores it. It returns
// domain.ErrEmailTaken when the address is already registered.
func (uc *AuthUseCase) Register(
	ctx context.Context,
	email, password, name string,
) (*domain.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	user, err := domain.NewUser(email, hash, name)
	if err != nil {
		return nil, err
	}

	return uc.repo.Create(ctx, user)
}

// Login returns an access token when the credentials are right.
//
// Every failure returns domain.ErrInvalidCredentials, and an unknown email
// still pays the cost of a password verification: both choices exist so the
// response cannot reveal whether an address is registered.
func (uc *AuthUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := uc.repo.GetByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			auth.BurnTime()

			return "", domain.ErrInvalidCredentials
		}

		return "", fmt.Errorf("looking up user: %w", err)
	}

	if err := auth.VerifyPassword(password, user.PasswordHash); err != nil {
		if errors.Is(err, auth.ErrMismatchedPassword) {
			return "", domain.ErrInvalidCredentials
		}

		return "", fmt.Errorf("verifying password: %w", err)
	}

	token, err := uc.tokens.Generate(user.ID)
	if err != nil {
		return "", fmt.Errorf("issuing token: %w", err)
	}

	return token, nil
}

// CurrentUser returns the account behind an authenticated request.
func (uc *AuthUseCase) CurrentUser(ctx context.Context, userID string) (*domain.User, error) {
	return uc.repo.GetByID(ctx, userID)
}
