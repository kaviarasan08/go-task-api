package middleware

import (
	"context"
	"go_task_api/internal/auth"
	"go_task_api/internal/response"
	"log/slog"
	"net/http"
	"strings"
)

type userIDKey struct{}


func AuthMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			authHeader := r.Header.Get("Authorization")

			if !strings.HasPrefix(authHeader, "Bearer ") {
				logger.Warn("Missing or invalid authorization header",
					"path", r.URL.Path,
				)

				response.WriteJsonError(w, "Missing or Invalid Authorization Header", http.StatusUnauthorized)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")

			if token == "" {
				logger.Warn("Missing authentication token",
					"path", r.URL.Path,
				)

				response.WriteJsonError(w, "Missing Token", http.StatusUnauthorized)
				return
			}

			claims, err := auth.ValidateToken(token)

			if err != nil {
				logger.Warn("JWT validation failed",
					"path", r.URL.Path,
					"error", err,
				)

				response.WriteJsonError(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			logger.Debug("JWT validated successfully",
				"user_id", claims.UserID,
			)

			ctx := context.WithValue(r.Context(), userIDKey{}, claims.UserID)

			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}

func GetUserId(ctx context.Context) (int64, bool) {
	userId, ok := ctx.Value(userIDKey{}).(int64)
	return userId, ok
}