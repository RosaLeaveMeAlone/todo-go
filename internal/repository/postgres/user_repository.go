package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
	"github.com/RosaLeaveMeAlone/todo-app/internal/repository/postgres/generated"
)

// uniqueViolation is the SQLSTATE code PostgreSQL returns when an insert breaks
// a UNIQUE constraint.
const uniqueViolation = "23505"

// UserRepository stores users in PostgreSQL.
type UserRepository struct {
	queries *generated.Queries
}

// NewUserRepository creates a UserRepository backed by pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{queries: generated.New(pool)}
}

// Create inserts a user and returns it with the values the database filled in.
//
// A duplicated email surfaces as domain.ErrEmailTaken. The UNIQUE constraint is
// the only source of truth here: checking whether the address exists before
// inserting would leave a window where two concurrent sign-ups both pass the
// check and one of them fails anyway.
func (r *UserRepository) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	row, err := r.queries.CreateUser(ctx, generated.CreateUserParams{
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Name:         user.Name,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return nil, domain.ErrEmailTaken
		}

		return nil, fmt.Errorf("inserting user: %w", err)
	}

	return toDomainUser(row), nil
}

// toDomainUser converts a database row into an entity, so pgx types never leak
// past this package.
func toDomainUser(row generated.User) *domain.User {
	return &domain.User{
		ID:           uuidToString(row.ID),
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		Name:         row.Name,
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}
}

func uuidToString(id pgtype.UUID) string {
	value, err := id.Value()
	if err != nil {
		return ""
	}

	text, ok := value.(string)
	if !ok {
		return ""
	}

	return text
}

// GetByEmail looks a user up by address. It returns domain.ErrUserNotFound when
// there is no match, so callers never have to know about pgx.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}

		return nil, fmt.Errorf("selecting user by email: %w", err)
	}

	return toDomainUser(row), nil
}

// GetByID looks a user up by identifier. It returns domain.ErrUserNotFound when
// there is no match.
func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(id); err != nil {
		// The ID comes from a token we signed, so a malformed one means the
		// row it pointed at is gone or the token is forged.
		return nil, domain.ErrUserNotFound
	}

	row, err := r.queries.GetUserByID(ctx, uuid)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}

		return nil, fmt.Errorf("selecting user by id: %w", err)
	}

	return toDomainUser(row), nil
}
