-- name: CreatePasswordResetToken :exec
INSERT INTO password_reset_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3);

-- name: ConsumePasswordResetToken :one
-- Claiming the token and checking it are the same statement, so two concurrent
-- requests cannot both pass the check. No row means invalid, expired or spent.
UPDATE password_reset_tokens
SET used_at = NOW()
WHERE token_hash = $1
  AND used_at IS NULL
  AND expires_at > NOW()
RETURNING user_id;

-- name: InvalidateUserResetTokens :exec
UPDATE password_reset_tokens
SET used_at = NOW()
WHERE user_id = $1
  AND used_at IS NULL;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2,
    updated_at    = NOW()
WHERE id = $1;
