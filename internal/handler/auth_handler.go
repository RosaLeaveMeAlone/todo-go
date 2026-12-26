package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
)

// AuthUseCase is what this handler needs from the application layer.
type AuthUseCase interface {
	Register(ctx context.Context, email, password, name string) (*domain.User, error)
}

// Validator reports which fields of a payload are invalid.
type Validator interface {
	Validate(payload any) map[string]string
}

// AuthHandler exposes the authentication endpoints.
type AuthHandler struct {
	usecase   AuthUseCase
	validator Validator
	logger    *slog.Logger
}

// NewAuthHandler creates an AuthHandler.
func NewAuthHandler(usecase AuthUseCase, validator Validator, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{usecase: usecase, validator: validator, logger: logger}
}

// registerRequest is the body of POST /api/v1/auth/register.
//
// The password rules follow OWASP ASVS: a 12 character minimum and no
// composition rules, because length protects better than forced symbols.
type registerRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=12,max=64"`
	Name     string `json:"name"     validate:"required,min=1,max=100"`
}

// userResponse is what the API returns. It deliberately has no password field.
type userResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Register creates a new account.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeError(w, h.logger, http.StatusBadRequest, decodeMessage(err))

		return
	}

	if fields := h.validator.Validate(req); fields != nil {
		writeFieldErrors(w, h.logger, fields)

		return
	}

	user, err := h.usecase.Register(r.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		h.writeRegisterError(w, r, err)

		return
	}

	writeJSON(w, h.logger, http.StatusCreated, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
	})
}

func (h *AuthHandler) writeRegisterError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrEmailTaken):
		writeError(w, h.logger, http.StatusConflict, "email is already registered")
	case errors.Is(err, domain.ErrEmptyEmail),
		errors.Is(err, domain.ErrInvalidEmail),
		errors.Is(err, domain.ErrEmptyName):
		writeError(w, h.logger, http.StatusUnprocessableEntity, err.Error())
	default:
		h.logger.ErrorContext(r.Context(), "could not register user", slog.Any("error", err))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")
	}
}
