package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
	"github.com/RosaLeaveMeAlone/todo-app/internal/repository/postgres/generated"
)

// PasswordResetRepository stores the tokens that let a user set a new password.
type PasswordResetRepository struct {
	pool    *pgxpool.Pool
	queries *generated.Queries
}

// NewPasswordResetRepository creates a PasswordResetRepository backed by pool.
// The pool is kept because redeeming a token spans several statements that have
// to succeed or fail together.
func NewPasswordResetRepository(pool *pgxpool.Pool) *PasswordResetRepository {
	return &PasswordResetRepository{pool: pool, queries: generated.New(pool)}
}

// Create stores a token hash for a user.
func (r *PasswordResetRepository) Create(
	ctx context.Context,
	userID, tokenHash string,
	expiresAt time.Time,
) error {
	id, err := parseUUID(userID)
	if err != nil {
		return domain.ErrUserNotFound
	}

	err = r.queries.CreatePasswordResetToken(ctx, generated.CreatePasswordResetTokenParams{
		UserID:    id,
		TokenHash: tokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("inserting password reset token: %w", err)
	}

	return nil
}

// Redeem spends a token and sets the new password.
//
// The three writes run in one transaction, so a failure cannot leave a token
// marked as used while the password stayed the same. It returns
// domain.ErrInvalidResetToken when the token is unknown, expired or already
// spent.
func (r *PasswordResetRepository) Redeem(
	ctx context.Context,
	tokenHash, newPasswordHash string,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}

	// Rolls back unless Commit already ran, in which case it is a no-op.
	defer func() { _ = tx.Rollback(ctx) }()

	queries := r.queries.WithTx(tx)

	userID, err := queries.ConsumePasswordResetToken(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrInvalidResetToken
		}

		return fmt.Errorf("consuming password reset token: %w", err)
	}

	err = queries.UpdateUserPassword(ctx, generated.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: newPasswordHash,
	})
	if err != nil {
		return fmt.Errorf("updating password: %w", err)
	}

	// Anyone who asked for a reset earlier should not still hold a usable link
	// once the password has changed.
	if err := queries.InvalidateUserResetTokens(ctx, userID); err != nil {
		return fmt.Errorf("invalidating remaining tokens: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

func parseUUID(id string) (pgtype.UUID, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(id); err != nil {
		return pgtype.UUID{}, fmt.Errorf("parsing uuid %q: %w", id, err)
	}

	return uuid, nil
}
