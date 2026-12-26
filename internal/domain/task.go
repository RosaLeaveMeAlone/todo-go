package domain

import (
	"errors"
	"strings"
	"time"
)

// Errors returned when a Task cannot be built or changed.
var (
	ErrEmptyTaskOwner = errors.New("task owner is required")
	ErrEmptyTitle     = errors.New("title is required")
	ErrTitleTooLong   = errors.New("title is too long")
	ErrDescTooLong    = errors.New("description is too long")
	ErrTaskNotFound   = errors.New("task not found")
)

// Limits on the text a task can carry. They live here rather than only in the
// request struct so a caller that never speaks HTTP is held to the same rules.
const (
	MaxTitleLength       = 200
	MaxDescriptionLength = 2000
)

// Task is something a user wants to get done.
type Task struct {
	ID          string
	UserID      string
	Title       string
	Description string
	Done        bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewTask builds a valid Task, or fails.
//
// ID and the timestamps are left empty on purpose; the database fills them in.
func NewTask(userID, title, description string) (*Task, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, ErrEmptyTaskOwner
	}

	title, description, err := cleanTaskText(title, description)
	if err != nil {
		return nil, err
	}

	return &Task{
		UserID:      userID,
		Title:       title,
		Description: description,
	}, nil
}

// Update changes what a task says, keeping it valid.
func (t *Task) Update(title, description string) error {
	title, description, err := cleanTaskText(title, description)
	if err != nil {
		return err
	}

	t.Title = title
	t.Description = description

	return nil
}

// BelongsTo reports whether userID owns this task. Ownership is checked in the
// query as well; this exists for callers that already hold the task.
func (t *Task) BelongsTo(userID string) bool {
	return t.UserID == userID
}

func cleanTaskText(title, description string) (string, string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", "", ErrEmptyTitle
	}

	// Counted in runes, not bytes, so an accented or emoji title is not cut
	// short for being made of multi-byte characters.
	if len([]rune(title)) > MaxTitleLength {
		return "", "", ErrTitleTooLong
	}

	description = strings.TrimSpace(description)
	if len([]rune(description)) > MaxDescriptionLength {
		return "", "", ErrDescTooLong
	}

	return title, description, nil
}
