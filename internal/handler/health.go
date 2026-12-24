// Package handler contains the HTTP adapters of the application.
package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// HealthHandler reports whether the service is up.
type HealthHandler struct {
	logger *slog.Logger
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(logger *slog.Logger) *HealthHandler {
	return &HealthHandler{logger: logger}
}

type healthResponse struct {
	Status string `json:"status"`
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(healthResponse{Status: "ok"}); err != nil {
		h.logger.ErrorContext(r.Context(), "could not encode health response",
			slog.Any("error", err))
	}
}
