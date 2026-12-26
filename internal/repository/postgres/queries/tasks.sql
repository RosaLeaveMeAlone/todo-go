-- name: CreateTask :one
INSERT INTO tasks (user_id, title, description)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetTask :one
-- Ownership is part of the lookup, not a check afterwards: a task that belongs
-- to somebody else is simply not found.
SELECT * FROM tasks
WHERE id = $1 AND user_id = $2;

-- name: GetTaskForUpdate :one
-- Same as GetTask, but holds the row until the transaction ends so a
-- read-modify-write cannot lose a concurrent change.
SELECT * FROM tasks
WHERE id = $1 AND user_id = $2
FOR UPDATE;

-- name: ListTasks :many
SELECT * FROM tasks
WHERE user_id = $1
  AND (sqlc.narg('done')::boolean IS NULL OR done = sqlc.narg('done')::boolean)
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountTasks :one
SELECT count(*) FROM tasks
WHERE user_id = $1
  AND (sqlc.narg('done')::boolean IS NULL OR done = sqlc.narg('done')::boolean);

-- name: UpdateTask :one
UPDATE tasks
SET title       = $3,
    description = $4,
    done        = $5,
    updated_at  = NOW()
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: DeleteTask :execrows
DELETE FROM tasks
WHERE id = $1 AND user_id = $2;
