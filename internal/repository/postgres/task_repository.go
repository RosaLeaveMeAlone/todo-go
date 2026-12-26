package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
	"github.com/RosaLeaveMeAlone/todo-app/internal/repository/postgres/generated"
)

// foreignKeyViolation is the SQLSTATE code PostgreSQL returns when a row points
// at something that is not there.
const foreignKeyViolation = "23503"

// TaskRepository stores tasks in PostgreSQL.
//
// Every method takes the owner and puts it in the WHERE clause. Asking the
// database for "this task, if it is yours" rather than fetching it and checking
// afterwards means a forgotten check cannot expose somebody else's rows.
type TaskRepository struct {
	pool    *pgxpool.Pool
	queries *generated.Queries
}

// NewTaskRepository creates a TaskRepository backed by pool.
func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool, queries: generated.New(pool)}
}

// Create stores a task and returns it with the values the database filled in.
func (r *TaskRepository) Create(ctx context.Context, task *domain.Task) (*domain.Task, error) {
	ownerID, err := parseUUID(task.UserID)
	if err != nil {
		return nil, domain.ErrUserNotFound
	}

	row, err := r.queries.CreateTask(ctx, generated.CreateTaskParams{
		UserID:      ownerID,
		Title:       task.Title,
		Description: task.Description,
	})
	if err != nil {
		// The owner comes from a signed token, so a broken foreign key means
		// the account was deleted while the token was still valid. That is the
		// same situation /me reports as unauthorised, not a server fault.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
			return nil, domain.ErrUserNotFound
		}

		return nil, fmt.Errorf("inserting task: %w", err)
	}

	return toDomainTask(row), nil
}

// GetByID returns a task owned by userID, or domain.ErrTaskNotFound.
func (r *TaskRepository) GetByID(ctx context.Context, id, userID string) (*domain.Task, error) {
	taskID, ownerID, err := parseTaskIDs(id, userID)
	if err != nil {
		return nil, domain.ErrTaskNotFound
	}

	row, err := r.queries.GetTask(ctx, generated.GetTaskParams{ID: taskID, UserID: ownerID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTaskNotFound
		}

		return nil, fmt.Errorf("selecting task: %w", err)
	}

	return toDomainTask(row), nil
}

// List returns a page of tasks owned by userID, newest first, and how many
// match in total. A nil done filter means every task.
func (r *TaskRepository) List(
	ctx context.Context,
	userID string,
	done *bool,
	limit, offset int,
) ([]*domain.Task, int, error) {
	ownerID, err := parseUUID(userID)
	if err != nil {
		return nil, 0, domain.ErrUserNotFound
	}

	rows, err := r.queries.ListTasks(ctx, generated.ListTasksParams{
		UserID: ownerID,
		Done:   done,
		Limit:  toInt32(limit),
		Offset: toInt32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("selecting tasks: %w", err)
	}

	total, err := r.queries.CountTasks(ctx, generated.CountTasksParams{
		UserID: ownerID,
		Done:   done,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("counting tasks: %w", err)
	}

	tasks := make([]*domain.Task, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, toDomainTask(row))
	}

	return tasks, int(total), nil
}

// Update reads a task, hands it to apply, and stores whatever apply left behind.
//
// The read and the write share a transaction and the row is locked while apply
// runs, so two concurrent edits cannot each read the old task and overwrite one
// another. The caller supplies the change; this method only guarantees it is
// applied to a task nobody else is touching.
func (r *TaskRepository) Update(
	ctx context.Context,
	id, userID string,
	apply func(*domain.Task) error,
) (*domain.Task, error) {
	taskID, ownerID, err := parseTaskIDs(id, userID)
	if err != nil {
		return nil, domain.ErrTaskNotFound
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("starting transaction: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	queries := r.queries.WithTx(tx)

	row, err := queries.GetTaskForUpdate(ctx, generated.GetTaskForUpdateParams{
		ID:     taskID,
		UserID: ownerID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTaskNotFound
		}

		return nil, fmt.Errorf("selecting task for update: %w", err)
	}

	task := toDomainTask(row)

	if err := apply(task); err != nil {
		return nil, err
	}

	updated, err := queries.UpdateTask(ctx, generated.UpdateTaskParams{
		ID:          taskID,
		UserID:      ownerID,
		Title:       task.Title,
		Description: task.Description,
		Done:        task.Done,
	})
	if err != nil {
		return nil, fmt.Errorf("updating task: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	return toDomainTask(updated), nil
}

// Delete removes a task owned by userID, or returns domain.ErrTaskNotFound.
func (r *TaskRepository) Delete(ctx context.Context, id, userID string) error {
	taskID, ownerID, err := parseTaskIDs(id, userID)
	if err != nil {
		return domain.ErrTaskNotFound
	}

	affected, err := r.queries.DeleteTask(ctx, generated.DeleteTaskParams{
		ID:     taskID,
		UserID: ownerID,
	})
	if err != nil {
		return fmt.Errorf("deleting task: %w", err)
	}

	// Zero rows means the task is gone or was never theirs. Both answer the
	// same way, so a caller cannot use this to discover other people's ids.
	if affected == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func toDomainTask(row generated.Task) *domain.Task {
	return &domain.Task{
		ID:          uuidToString(row.ID),
		UserID:      uuidToString(row.UserID),
		Title:       row.Title,
		Description: row.Description,
		Done:        row.Done,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}

func parseTaskIDs(id, userID string) (taskID, ownerID pgtype.UUID, err error) {
	taskID, err = parseUUID(id)
	if err != nil {
		return taskID, ownerID, err
	}

	ownerID, err = parseUUID(userID)

	return taskID, ownerID, err
}

// toInt32 clamps a value into what LIMIT and OFFSET accept.
//
// The offset is derived from a page number the client chose, so ?page=200000000
// would overflow a signed 32 bit integer and wrap into a negative offset.
// Clamping answers with an empty page instead, which is what asking for a page
// past the end should do.
func toInt32(n int) int32 {
	switch {
	case n < 0:
		return 0
	case n > math.MaxInt32:
		return math.MaxInt32
	default:
		return int32(n)
	}
}
