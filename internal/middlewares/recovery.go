package middlewares

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// internalErrorBody is written by hand rather than encoded: a panic means the
// process is already in a state we do not trust, so the fewer moving parts the
// better.
const internalErrorBody = `{"error":"internal server error"}`

// Recovery turns a panic into a 500 response and logs it with its stack trace.
//
// The body is JSON like every other error this API returns. http.Error would
// answer text/plain, which breaks a client exactly when it most needs to read
// the error.
func Recovery(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.ErrorContext(r.Context(), "panic recovered",
						slog.Any("error", err),
						slog.String("path", r.URL.Path),
						slog.String("stack", string(debug.Stack())),
					)

					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)

					if _, err := w.Write([]byte(internalErrorBody)); err != nil {
						logger.ErrorContext(r.Context(), "could not write the error response",
							slog.Any("error", err))
					}
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
