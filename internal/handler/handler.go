// Package handler contains the HTTP adapters of the application.
package handler

import (
	"log/slog"
	"net/http"

	"github.com/RosaLeaveMeAlone/todo-app/internal/middlewares"
)

// Validator reports which fields of a payload are invalid.
type Validator interface {
	Validate(payload any) map[string]string
}

// base holds what every handler needs. Embedding it promotes the fields, so a
// handler still writes h.logger and h.validator as if they were its own.
type base struct {
	logger    *slog.Logger
	validator Validator
}

// AuthedFunc is a handler that cannot run without knowing who is calling.
type AuthedFunc func(w http.ResponseWriter, r *http.Request, userID string)

// Authed turns an AuthedFunc into an ordinary handler, pulling the user out of
// the context on its behalf.
//
// The point is not the lines it saves, it is where the change lands: the lookup
// lives in one place instead of in every handler. And because an AuthedFunc is
// not an http.HandlerFunc, the compiler will not let one be registered on a mux
// directly, so a new endpoint cannot skip it by accident.
func (b base) Authed(fn AuthedFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middlewares.UserIDFromContext(r.Context())
		if !ok {
			// Reaching this means the route was registered outside the
			// protected group. That is a wiring mistake, not a client error.
			b.logger.ErrorContext(r.Context(), "route is missing the auth middleware",
				slog.String("path", r.URL.Path))
			writeError(w, b.logger, http.StatusInternalServerError, "internal server error")

			return
		}

		fn(w, r, userID)
	}
}
