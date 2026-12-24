// Package logger builds the application logger.
package logger

import (
	"io"
	"log/slog"
)

// New creates a structured JSON logger writing to out.
func New(out io.Writer) *slog.Logger {
	handler := slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	return slog.New(handler)
}
