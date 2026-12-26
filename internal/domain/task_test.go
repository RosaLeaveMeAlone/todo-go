package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewTask(t *testing.T) {
	cases := []struct {
		name        string
		userID      string
		title       string
		description string
		wantErr     error
	}{
		{"valid", "user-1", "Buy milk", "two litres", nil},
		{"description may be empty", "user-1", "Buy milk", "", nil},
		{"title is trimmed", "user-1", "   Buy milk   ", "", nil},
		{"title at the limit", "user-1", strings.Repeat("a", MaxTitleLength), "", nil},
		{"title is counted in runes", "user-1", strings.Repeat("é", MaxTitleLength), "", nil},
		{"no owner", "", "Buy milk", "", ErrEmptyTaskOwner},
		{"empty title", "user-1", "", "", ErrEmptyTitle},
		{"whitespace title", "user-1", "   ", "", ErrEmptyTitle},
		{"title too long", "user-1", strings.Repeat("a", MaxTitleLength+1), "", ErrTitleTooLong},
		{"description too long", "user-1", "Buy milk", strings.Repeat("a", MaxDescriptionLength+1), ErrDescTooLong},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			task, err := NewTask(testCase.userID, testCase.title, testCase.description)

			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}

			if testCase.wantErr != nil {
				return
			}

			if task.Title != strings.TrimSpace(testCase.title) {
				t.Errorf("title = %q, want it trimmed", task.Title)
			}

			if task.Done {
				t.Error("a new task should not be done")
			}

			if task.ID != "" {
				t.Errorf("id = %q, want it left to the database", task.ID)
			}
		})
	}
}

func TestTaskUpdate(t *testing.T) {
	task, err := NewTask("user-1", "Buy milk", "two litres")
	if err != nil {
		t.Fatalf("NewTask: %v", err)
	}

	if err := task.Update("Buy bread", "sourdough"); err != nil {
		t.Fatalf("Update: %v", err)
	}

	if task.Title != "Buy bread" || task.Description != "sourdough" {
		t.Fatalf("task = %+v, want the new text", task)
	}

	// A rejected update must leave the task exactly as it was.
	if err := task.Update("", "whatever"); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("err = %v, want ErrEmptyTitle", err)
	}

	if task.Title != "Buy bread" || task.Description != "sourdough" {
		t.Fatalf("task = %+v, want it unchanged after a failed update", task)
	}
}

func TestTaskBelongsTo(t *testing.T) {
	task, err := NewTask("user-1", "Buy milk", "")
	if err != nil {
		t.Fatalf("NewTask: %v", err)
	}

	if !task.BelongsTo("user-1") {
		t.Error("the owner should be recognised")
	}

	if task.BelongsTo("user-2") {
		t.Error("another user must not be recognised as the owner")
	}
}
