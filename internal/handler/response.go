package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

// errorResponse is the shape every failure uses, so a client can always parse
// the body the same way.
type errorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, logger *slog.Logger, status int, payload any) {
	// A 204 carries no body, so announcing a type for it would be noise.
	if payload == nil {
		w.WriteHeader(status)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// The status line is already on the wire, so recording it is all that
		// is left to do.
		logger.Error("could not encode response body", slog.Any("error", err))
	}
}

func writeError(w http.ResponseWriter, logger *slog.Logger, status int, message string) {
	writeJSON(w, logger, status, errorResponse{Error: message})
}

func writeFieldErrors(w http.ResponseWriter, logger *slog.Logger, fields map[string]string) {
	writeJSON(w, logger, http.StatusUnprocessableEntity, errorResponse{
		Error:  "validation failed",
		Fields: fields,
	})
}

// decodeJSON reads exactly one JSON object from the body into dst.
//
// It returns false when the body could not be used, having already written the
// response, so callers only need: if !decodeJSON(...) { return }.
func decodeJSON(w http.ResponseWriter, r *http.Request, logger *slog.Logger, dst any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		status, message := decodeFailure(err)
		writeError(w, logger, status, message)

		return false
	}

	// A second object means the client sent something we are not reading. The
	// decoder would ignore it in silence, which is the kind of mismatch that
	// turns into a security report later.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, logger, http.StatusBadRequest,
			"request body must contain a single JSON object")

		return false
	}

	return true
}

// decodeFailure explains why a request body could not be decoded. Saying "not
// valid JSON" for an unknown field would be misleading: the JSON parsed fine,
// it just carried something the endpoint does not accept.
func decodeFailure(err error) (int, string) {
	var (
		syntaxErr *json.SyntaxError
		typeErr   *json.UnmarshalTypeError
		tooLarge  *http.MaxBytesError
	)

	switch {
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge,
			fmt.Sprintf("request body must be %d bytes or less", tooLarge.Limit)
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		return http.StatusBadRequest, "request body is not valid JSON"
	case errors.Is(err, io.EOF):
		return http.StatusBadRequest, "request body is empty"
	case errors.As(err, &typeErr):
		return http.StatusBadRequest, fmt.Sprintf("field %q has the wrong type", typeErr.Field)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return http.StatusBadRequest, strings.TrimPrefix(err.Error(), "json: ")
	default:
		return http.StatusBadRequest, "request body could not be decoded"
	}
}
