package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
	"github.com/RosaLeaveMeAlone/todo-app/internal/middlewares"
	"github.com/RosaLeaveMeAlone/todo-app/internal/usecase"
)

// Pagination bounds. A client that asks for more than the maximum gets the
// maximum rather than an error: the request is reasonable, the number is not.
const (
	defaultPerPage = 20
	maxPerPage     = 100
)

// TaskUseCase is what this handler needs from the application layer.
type TaskUseCase interface {
	Create(ctx context.Context, userID, title, description string) (*domain.Task, error)
	Get(ctx context.Context, id, userID string) (*domain.Task, error)
	List(ctx context.Context, userID string, done *bool, limit, offset int) ([]*domain.Task, int, error)
	Update(ctx context.Context, id, userID string, patch usecase.TaskPatch) (*domain.Task, error)
	Delete(ctx context.Context, id, userID string) error
}

// TaskHandler exposes the task endpoints.
type TaskHandler struct {
	usecase   TaskUseCase
	validator Validator
	logger    *slog.Logger
}

// NewTaskHandler creates a TaskHandler.
func NewTaskHandler(usecase TaskUseCase, validator Validator, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{usecase: usecase, validator: validator, logger: logger}
}

type createTaskRequest struct {
	Title       string `json:"title"       validate:"required,min=1,max=200"`
	Description string `json:"description" validate:"max=2000"`
}

// updateTaskRequest uses pointers so a missing field can be told apart from one
// that was sent empty. With plain strings, {} and {"title":""} arrive
// identical, and a PATCH could not know which fields to leave alone.
type updateTaskRequest struct {
	Title       *string `json:"title"       validate:"omitempty,min=1,max=200"`
	Description *string `json:"description" validate:"omitempty,max=2000"`
	Done        *bool   `json:"done"`
}

type taskResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// taskListResponse carries a page along with what the client needs to ask for
// the next one.
type taskListResponse struct {
	Data       []taskResponse `json:"data"`
	Page       int            `json:"page"`
	PerPage    int            `json:"per_page"`
	Total      int            `json:"total"`
	TotalPages int            `json:"total_pages"`
}

// Create stores a new task for the authenticated user.
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var req createTaskRequest

	if !decodeJSON(w, r, h.logger, &req) {
		return
	}

	if fields := h.validator.Validate(req); fields != nil {
		writeFieldErrors(w, h.logger, fields)

		return
	}

	task, err := h.usecase.Create(r.Context(), userID, req.Title, req.Description)
	if err != nil {
		h.writeTaskError(w, r, err)

		return
	}

	writeJSON(w, h.logger, http.StatusCreated, toTaskResponse(task))
}

// List returns a page of the user's tasks.
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	page, perPage := pagination(r)

	done, err := doneFilter(r)
	if err != nil {
		writeFieldErrors(w, h.logger, map[string]string{"done": err.Error()})

		return
	}

	tasks, total, err := h.usecase.List(r.Context(), userID, done, perPage, (page-1)*perPage)
	if err != nil {
		h.writeTaskError(w, r, err)

		return
	}

	data := make([]taskResponse, 0, len(tasks))
	for _, task := range tasks {
		data = append(data, toTaskResponse(task))
	}

	writeJSON(w, h.logger, http.StatusOK, taskListResponse{
		Data:       data,
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages(total, perPage),
	})
}

// Get returns one of the user's tasks.
func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	task, err := h.usecase.Get(r.Context(), r.PathValue("id"), userID)
	if err != nil {
		h.writeTaskError(w, r, err)

		return
	}

	writeJSON(w, h.logger, http.StatusOK, toTaskResponse(task))
}

// Update changes the fields a PATCH actually sent.
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var req updateTaskRequest

	if !decodeJSON(w, r, h.logger, &req) {
		return
	}

	if fields := h.validator.Validate(req); fields != nil {
		writeFieldErrors(w, h.logger, fields)

		return
	}

	patch := usecase.TaskPatch{
		Title:       req.Title,
		Description: req.Description,
		Done:        req.Done,
	}

	if patch.IsEmpty() {
		writeError(w, h.logger, http.StatusUnprocessableEntity,
			"send at least one of title, description or done")

		return
	}

	task, err := h.usecase.Update(r.Context(), r.PathValue("id"), userID, patch)
	if err != nil {
		h.writeTaskError(w, r, err)

		return
	}

	writeJSON(w, h.logger, http.StatusOK, toTaskResponse(task))
}

// Delete removes one of the user's tasks.
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	if err := h.usecase.Delete(r.Context(), r.PathValue("id"), userID); err != nil {
		h.writeTaskError(w, r, err)

		return
	}

	writeJSON(w, h.logger, http.StatusNoContent, nil)
}

// requireUser pulls the authenticated user out of the context. A missing one
// means the route was registered without RequireAuth, which is a wiring
// mistake and not something the client did.
func (h *TaskHandler) requireUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := middlewares.UserIDFromContext(r.Context())
	if !ok {
		h.logger.ErrorContext(r.Context(), "route is missing the auth middleware",
			slog.String("path", r.URL.Path))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")

		return "", false
	}

	return userID, true
}

func (h *TaskHandler) writeTaskError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	// A task owned by somebody else is reported as missing, not as forbidden.
	// A 403 would confirm that the id exists.
	case errors.Is(err, domain.ErrTaskNotFound):
		writeError(w, h.logger, http.StatusNotFound, "task not found")
	// The token is still signed correctly, but the account behind it is gone.
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, h.logger, http.StatusUnauthorized, "a valid access token is required")
	case errors.Is(err, domain.ErrEmptyTitle),
		errors.Is(err, domain.ErrTitleTooLong):
		writeFieldErrors(w, h.logger, map[string]string{"title": err.Error()})
	case errors.Is(err, domain.ErrDescTooLong):
		writeFieldErrors(w, h.logger, map[string]string{"description": err.Error()})
	default:
		h.logger.ErrorContext(r.Context(), "task operation failed", slog.Any("error", err))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")
	}
}

func toTaskResponse(task *domain.Task) taskResponse {
	return taskResponse{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Done:        task.Done,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// pagination reads page and per_page, clamping anything out of range instead of
// rejecting it.
func pagination(r *http.Request) (page, perPage int) {
	page = positiveIntParam(r, "page", 1)

	perPage = positiveIntParam(r, "per_page", defaultPerPage)
	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	return page, perPage
}

func positiveIntParam(r *http.Request, name string, fallback int) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return fallback
	}

	return value
}

// doneFilter reads the optional done query parameter. Absent means no filter.
func doneFilter(r *http.Request) (*bool, error) {
	raw := r.URL.Query().Get("done")
	if raw == "" {
		return nil, nil
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, errors.New("must be true or false")
	}

	return &value, nil
}

func totalPages(total, perPage int) int {
	if total == 0 {
		return 0
	}

	return (total + perPage - 1) / perPage
}
