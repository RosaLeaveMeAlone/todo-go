package middlewares

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
)

// TokenVerifier checks an access token and returns the user it belongs to.
// Declaring it here instead of taking *auth.JWTManager keeps this middleware
// testable with a stub.
type TokenVerifier interface {
	Verify(token string) (string, error)
}

// userIDKey is an unexported empty struct, so no other package can build the
// same key and overwrite or read this value by accident. A plain string would
// collide with any other package that happened to use the same text.
type userIDKey struct{}

const unauthorizedBody = `{"error":"a valid access token is required"}`

// RequireAuth rejects a request unless it carries a valid bearer token, and
// puts the user ID in the context for the handlers behind it.
func RequireAuth(verifier TokenVerifier, logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := bearerToken(r.Header.Get("Authorization"))
			if !ok {
				writeUnauthorized(w, logger)

				return
			}

			userID, err := verifier.Verify(token)
			if err != nil {
				// Logged at debug: an expired or forged token is traffic, not
				// a fault of ours, and logging it at error level would turn
				// any scanner into noise.
				logger.DebugContext(r.Context(), "rejected access token",
					slog.Any("error", err),
					slog.String("path", r.URL.Path),
				)

				writeUnauthorized(w, logger)

				return
			}

			ctx := context.WithValue(r.Context(), userIDKey{}, userID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext returns the authenticated user, and false when the request
// did not pass through RequireAuth. Callers must check: treating a missing ID
// as an empty string would silently query somebody else's rows.
func UserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey{}).(string)

	return userID, ok && userID != ""
}

// bearerToken pulls the credentials out of an Authorization header. The scheme
// is matched case-insensitively, as RFC 7235 requires.
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)

	return token, token != ""
}

func writeUnauthorized(w http.ResponseWriter, logger *slog.Logger) {
	// RFC 6750 asks for this header on every 401 from a bearer-protected
	// resource, so a client knows which scheme to retry with.
	w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)

	if _, err := w.Write([]byte(unauthorizedBody)); err != nil {
		logger.Error("could not write the unauthorized response", slog.Any("error", err))
	}
}
