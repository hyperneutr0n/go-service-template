package response

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

type APIErr struct {
	StatusCode int               `json:"-"`
	Message    string            `json:"error"`
	Details    map[string]string `json:"details,omitempty"`
}

func (e APIErr) Error() string {
	return fmt.Sprintf("API error: %d - %s", e.StatusCode, e.Message)
}

func NewAPIErr(code int, err error) APIErr {
	return APIErr{
		StatusCode: code,
		Message:    err.Error(),
	}
}

func InvalidRequestData(errors map[string]string) APIErr {
	return APIErr{
		StatusCode: http.StatusUnprocessableEntity,
		Message:    "Invalid request data",
		Details:    errors,
	}
}

func InvalidJSON() APIErr {
	return NewAPIErr(http.StatusBadRequest, fmt.Errorf("invalid JSON data"))
}

type APIFunc func(w http.ResponseWriter, r *http.Request) error

func Make(h APIFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if err == nil {
			return
		}

		if apiErr, ok := errors.AsType[APIErr](err); ok {
			if writeErr := SendJSON(w, apiErr.StatusCode, apiErr); writeErr != nil {
				slog.Error("Error sending JSON response",
					slog.String("path", r.URL.Path),
					slog.String("error", writeErr.Error()),
				)
			}
			return
		}

		slog.Error("Unhandled internal error",
			slog.String("path", r.URL.Path),
			slog.String("error", err.Error()),
		)

		if writeErr := SendJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "Internal server error",
		}); writeErr != nil {
			slog.Error("Error sending JSON response",
				slog.String("path", r.URL.Path),
				slog.String("error", writeErr.Error()),
			)
		}
	}
}
