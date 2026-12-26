package usecase

import (
	"context"

	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
)

// TaskRepository is what this package needs from storage.
//
// Every method takes the owner, because "the task with this id" is never a
// question this application asks: it always asks for "this user's task".
type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) (*domain.Task, error)
	GetByID(ctx context.Context, id, userID string) (*domain.Task, error)
	List(ctx context.Context, userID string, done *bool, limit, offset int) ([]*domain.Task, int, error)
	Update(ctx context.Context, id, userID string, apply func(*domain.Task) error) (*domain.Task, error)
	Delete(ctx context.Context, id, userID string) error
}

// TaskPatch carries the fields a PATCH actually sent. A nil field was left out
// of the request and must keep whatever value the task already had.
type TaskPatch struct {
	Title       *string
	Description *string
	Done        *bool
}

// IsEmpty reports whether the patch would change nothing.
func (p TaskPatch) IsEmpty() bool {
	return p.Title == nil && p.Description == nil && p.Done == nil
}

// TaskUseCase covers everything a user can do with their tasks.
type TaskUseCase struct {
	repo TaskRepository
}

// NewTaskUseCase creates a TaskUseCase.
func NewTaskUseCase(repo TaskRepository) *TaskUseCase {
	return &TaskUseCase{repo: repo}
}

// Create stores a new task for a user.
func (uc *TaskUseCase) Create(
	ctx context.Context,
	userID, title, description string,
) (*domain.Task, error) {
	task, err := domain.NewTask(userID, title, description)
	if err != nil {
		return nil, err
	}

	return uc.repo.Create(ctx, task)
}

// Get returns one of the user's tasks.
func (uc *TaskUseCase) Get(ctx context.Context, id, userID string) (*domain.Task, error) {
	return uc.repo.GetByID(ctx, id, userID)
}

// List returns a page of the user's tasks, newest first.
func (uc *TaskUseCase) List(
	ctx context.Context,
	userID string,
	done *bool,
	limit, offset int,
) ([]*domain.Task, int, error) {
	return uc.repo.List(ctx, userID, done, limit, offset)
}

// Update applies a patch to one of the user's tasks.
//
// The merge happens inside the repository's transaction, on the locked row, so
// the values validated here are the ones that get written.
func (uc *TaskUseCase) Update(
	ctx context.Context,
	id, userID string,
	patch TaskPatch,
) (*domain.Task, error) {
	return uc.repo.Update(ctx, id, userID, func(task *domain.Task) error {
		title, description := task.Title, task.Description

		if patch.Title != nil {
			title = *patch.Title
		}

		if patch.Description != nil {
			description = *patch.Description
		}

		// Goes through the entity so a patch is held to the same rules as a
		// brand new task.
		if err := task.Update(title, description); err != nil {
			return err
		}

		if patch.Done != nil {
			task.Done = *patch.Done
		}

		return nil
	})
}

// Delete removes one of the user's tasks.
func (uc *TaskUseCase) Delete(ctx context.Context, id, userID string) error {
	return uc.repo.Delete(ctx, id, userID)
}
