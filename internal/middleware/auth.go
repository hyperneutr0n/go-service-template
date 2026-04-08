package middleware

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/hyperneutr0n/go-service-template/internal/auth"
	"github.com/hyperneutr0n/go-service-template/internal/response"
)

type contextKey string

const userIDKey contextKey = "userID"

func RequireAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenStr, err := auth.GetBearerToken(r.Header)
			if err != nil {
				if err := response.SendJSON(
					w,
					http.StatusUnauthorized,
					map[string]string{"message": "Unauthorized: missing or malformed token"},
				); err != nil {
					slog.Error("Failed to write error response", slog.String("error", err.Error()))
				}
				return
			}

			userID, err := auth.ValidateJWT(tokenStr, secret)
			if err != nil {
				if err := response.SendJSON(
					w,
					http.StatusUnauthorized,
					map[string]string{"message": "Unauthorized: invalid or expired token"},
				); err != nil {
					slog.Error("Failed to write error response", slog.String("error", err.Error()))
				}
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
