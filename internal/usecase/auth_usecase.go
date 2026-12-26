// Package usecase holds the application rules.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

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

// PasswordResetRepository stores the single-use tokens behind a password reset.
type PasswordResetRepository interface {
	Create(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	Redeem(ctx context.Context, tokenHash, newPasswordHash string) error
}

// Notifier delivers messages to users. The use case does not care whether that
// means an email, an SMS or a line in the console.
type Notifier interface {
	SendPasswordReset(ctx context.Context, email, token string) error
}

// TokenIssuer signs the access tokens this package hands out.
type TokenIssuer interface {
	Generate(userID string) (string, error)
}

// resetTokenTTL is how long a password reset link stays usable. Short on
// purpose: the token is a temporary stand-in for a password.
const resetTokenTTL = time.Hour

// AuthUseCase covers signing up, signing in and recovering an account.
type AuthUseCase struct {
	repo     UserRepository
	resets   PasswordResetRepository
	tokens   TokenIssuer
	notifier Notifier
}

// NewAuthUseCase creates an AuthUseCase.
func NewAuthUseCase(
	repo UserRepository,
	resets PasswordResetRepository,
	tokens TokenIssuer,
	notifier Notifier,
) *AuthUseCase {
	return &AuthUseCase{repo: repo, resets: resets, tokens: tokens, notifier: notifier}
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

// ForgotPassword issues a reset token and hands it to the notifier.
//
// It reports no error when the address is unknown. Answering differently would
// turn this endpoint into a way of discovering which emails are registered,
// which is exactly what Login goes out of its way to avoid.
func (uc *AuthUseCase) ForgotPassword(ctx context.Context, email string) error {
	user, err := uc.repo.GetByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil
		}

		return fmt.Errorf("looking up user: %w", err)
	}

	token, hash, err := auth.NewResetToken()
	if err != nil {
		return fmt.Errorf("creating reset token: %w", err)
	}

	if err := uc.resets.Create(ctx, user.ID, hash, time.Now().Add(resetTokenTTL)); err != nil {
		return fmt.Errorf("storing reset token: %w", err)
	}

	if err := uc.notifier.SendPasswordReset(ctx, user.Email, token); err != nil {
		return fmt.Errorf("sending reset token: %w", err)
	}

	return nil
}

// ResetPassword spends a token and sets a new password. It returns
// domain.ErrInvalidResetToken when the token cannot be used.
func (uc *AuthUseCase) ResetPassword(ctx context.Context, token, newPassword string) error {
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hashing password: %w", err)
	}

	return uc.resets.Redeem(ctx, auth.HashResetToken(token), hash)
}
