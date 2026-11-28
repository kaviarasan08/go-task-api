package middleware

import (
	"context"
	"go_task_api/internal/auth"
	"go_task_api/internal/response"
	"net/http"
	"strings"
)

type userIDKey struct{}


func AuthMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.WriteJsonError(w, "Missing or Invalid Authorization Header", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")

		if token == "" {
			response.WriteJsonError(w, "Missing Token", http.StatusUnauthorized)
			return
		}

		claims, err := auth.ValidateToken(token)

		if err != nil {
			response.WriteJsonError(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey{}, claims.UserID)

		r = r.WithContext(ctx)

		_= claims

		next.ServeHTTP(w, r)
		
	})

}

func GetUserId(ctx context.Context) (int64, bool) {
	userId, ok := ctx.Value(userIDKey{}).(int64)
	return userId, ok
}