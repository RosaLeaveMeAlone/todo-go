package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/RosaLeaveMeAlone/todo-app/internal/domain"
	"github.com/RosaLeaveMeAlone/todo-app/internal/middlewares"
)

// AuthUseCase is what this handler needs from the application layer.
type AuthUseCase interface {
	Register(ctx context.Context, email, password, name string) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	CurrentUser(ctx context.Context, userID string) (*domain.User, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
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
	tokenTTL  time.Duration
}

// NewAuthHandler creates an AuthHandler.
func NewAuthHandler(
	usecase AuthUseCase,
	validator Validator,
	logger *slog.Logger,
	tokenTTL time.Duration,
) *AuthHandler {
	return &AuthHandler{usecase: usecase, validator: validator, logger: logger, tokenTTL: tokenTTL}
}

// registerRequest is the body of POST /api/v1/auth/register.
//
// The password rules follow OWASP ASVS: a 12 character minimum and no
// composition rules, because length protects better than forced symbols.
type registerRequest struct {
	Email    string `json:"email"    validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=12,max=64"`
	Name     string `json:"name"     validate:"required,min=1,max=100"`
}

// loginRequest is the body of POST /api/v1/auth/login. It carries no length
// rules: the stored password was validated when it was created, and rejecting a
// short attempt early would only leak how the rules changed over time.
type loginRequest struct {
	Email    string `json:"email"    validate:"required,email,max=254"`
	Password string `json:"password" validate:"required"`
}

// loginResponse carries the access token.
type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// forgotPasswordRequest is the body of POST /api/v1/auth/forgot-password.
type forgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email,max=254"`
}

// resetPasswordRequest is the body of POST /api/v1/auth/reset-password. The new
// password follows the same rules as a sign-up.
type resetPasswordRequest struct {
	Token       string `json:"token"        validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=12,max=64"`
}

// messageResponse is returned by endpoints that have nothing to hand back.
type messageResponse struct {
	Message string `json:"message"`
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

	if !decodeJSON(w, r, h.logger, &req) {
		return
	}

	// Surrounding spaces are a copy-and-paste artefact, not a typo worth
	// rejecting. The password is left untouched: a space there may be
	// deliberate.
	req.Email = strings.TrimSpace(req.Email)
	req.Name = strings.TrimSpace(req.Name)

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
	// The validator catches these first for HTTP traffic. They stay here as a
	// net for any other caller, and report the same shape so a client only ever
	// parses one.
	case errors.Is(err, domain.ErrEmptyEmail), errors.Is(err, domain.ErrInvalidEmail):
		writeFieldErrors(w, h.logger, map[string]string{"email": err.Error()})
	case errors.Is(err, domain.ErrEmptyName):
		writeFieldErrors(w, h.logger, map[string]string{"name": err.Error()})
	default:
		h.logger.ErrorContext(r.Context(), "could not register user", slog.Any("error", err))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")
	}
}

// Login exchanges credentials for an access token.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	if !decodeJSON(w, r, h.logger, &req) {
		return
	}

	req.Email = strings.TrimSpace(req.Email)

	if fields := h.validator.Validate(req); fields != nil {
		writeFieldErrors(w, h.logger, fields)

		return
	}

	token, err := h.usecase.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			writeError(w, h.logger, http.StatusUnauthorized, err.Error())

			return
		}

		h.logger.ErrorContext(r.Context(), "could not log user in", slog.Any("error", err))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")

		return
	}

	writeJSON(w, h.logger, http.StatusOK, loginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(h.tokenTTL.Seconds()),
	})
}

// Me returns the account behind the access token.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middlewares.UserIDFromContext(r.Context())
	if !ok {
		// Reaching this means the route was registered without RequireAuth.
		// That is a wiring mistake, not a client error, so it is logged loudly
		// and answered with a 500 rather than a 401.
		h.logger.ErrorContext(r.Context(), "route is missing the auth middleware",
			slog.String("path", r.URL.Path))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")

		return
	}

	user, err := h.usecase.CurrentUser(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			// The token is valid but the account is gone.
			writeError(w, h.logger, http.StatusUnauthorized, "a valid access token is required")

			return
		}

		h.logger.ErrorContext(r.Context(), "could not load the current user", slog.Any("error", err))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")

		return
	}

	writeJSON(w, h.logger, http.StatusOK, userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
	})
}

// ForgotPassword starts an account recovery.
//
// It answers 202 whether or not the address is registered, and says so in the
// message. Confirming that an email exists here would undo the care Login takes
// to keep that secret.
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest

	if !decodeJSON(w, r, h.logger, &req) {
		return
	}

	req.Email = strings.TrimSpace(req.Email)

	if fields := h.validator.Validate(req); fields != nil {
		writeFieldErrors(w, h.logger, fields)

		return
	}

	if err := h.usecase.ForgotPassword(r.Context(), req.Email); err != nil {
		h.logger.ErrorContext(r.Context(), "could not start a password reset", slog.Any("error", err))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")

		return
	}

	writeJSON(w, h.logger, http.StatusAccepted, messageResponse{
		Message: "if that email is registered, a reset token has been sent",
	})
}

// ResetPassword finishes an account recovery.
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest

	if !decodeJSON(w, r, h.logger, &req) {
		return
	}

	if fields := h.validator.Validate(req); fields != nil {
		writeFieldErrors(w, h.logger, fields)

		return
	}

	if err := h.usecase.ResetPassword(r.Context(), req.Token, req.NewPassword); err != nil {
		if errors.Is(err, domain.ErrInvalidResetToken) {
			writeError(w, h.logger, http.StatusBadRequest, err.Error())

			return
		}

		h.logger.ErrorContext(r.Context(), "could not reset the password", slog.Any("error", err))
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")

		return
	}

	writeJSON(w, h.logger, http.StatusOK, messageResponse{Message: "password updated"})
}
