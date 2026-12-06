package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// func TestAuthMiddlewareWithoutToken(t *testing.T) {
// 	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		w.WriteHeader(http.StatusOK)
// 	})

// 	request := httptest.NewRequest(http.MethodGet, "/tasks", nil)
// 	recorder := httptest.NewRecorder()

// 	handler := AuthMiddleware(nextHandler)
// 	handler.ServeHTTP(recorder, request)

// 	if recorder.Code != http.StatusUnauthorized {
// 		t.Errorf(
// 			"expected status %d, got %d",
// 			http.StatusUnauthorized,
// 			recorder.Code,
// 		)
// 	}
// }

func TestAuthMiddlewareInvalidHeaders(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{
			name:   "Missing Authorization header",
			header: "",
		},
		{
			name:   "Invalid Authorization header",
			header: "InvalidHeader",
		},
		{
			name:   "Empty Bearer token",
			header: "Bearer ",
		},
		{
			name:   "Invalid JWT token",
			header: "Bearer invalid.token.here",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 	w.WriteHeader(http.StatusOK)
			// })

			request := httptest.NewRequest(http.MethodGet, "/tasks", nil)
			request.Header.Set("Authorization", tt.header)

			recorder := httptest.NewRecorder()

			// handler := AuthMiddleware(nextHandler)
			// handler.ServeHTTP(recorder, request)

			if recorder.Code != http.StatusUnauthorized {
				t.Errorf(
					"expected status %d, got %d",
					http.StatusUnauthorized,
					recorder.Code,
				)
			}
		})
	}
}
