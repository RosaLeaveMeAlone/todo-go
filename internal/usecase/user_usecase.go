// Package usecase holds the application rules.
package usecase

import (
	"context"
	"fmt"

	"github.com/RosaLeaveMeAlone/todo-app/internal/auth"
	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
)

// UserRepository is what this package needs from storage. It is declared here,
// next to the code that consumes it, not next to the code that implements it:
// that is what lets the database be swapped without touching these rules.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
}

// UserUseCase orchestrates everything that can happen to a user.
type UserUseCase struct {
	repo UserRepository
}

// NewUserUseCase creates a UserUseCase.
func NewUserUseCase(repo UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

// Register hashes the password, builds the entity and stores it. It returns
// domain.ErrEmailTaken when the address is already registered.
func (uc *UserUseCase) Register(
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
