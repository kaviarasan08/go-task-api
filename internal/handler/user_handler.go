package handler

import (
	"encoding/json"
	"errors"
	"go_task_api/internal/response"
	"go_task_api/internal/service"
	"go_task_api/internal/validation"
	"net/http"
	"time"
)

type UserHandler struct {
	userService *service.UserService
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJsonError(w, "invalid JSON request", http.StatusBadRequest)
		return
	}

	user, err := h.userService.Register(
		r.Context(),
		req.Name,
		req.Email,
		req.Password,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserInput) {
			response.WriteJsonError(w, err.Error(), http.StatusBadRequest)
			return
		}

		var validationErr validation.ValidationError
		
		if errors.As(err, &validationErr) {
			response.WriteJsonError(
				w,
				validationErr.Message,
				http.StatusBadRequest,
			)
			return
		}
		response.WriteJsonError(w, "registration failed", http.StatusInternalServerError)
		return
	}

	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusCreated)

	// if err := json.NewEncoder(w).Encode(user); err != nil {
	// 	return
	// }
	response.WriteJsonSucess(w,"Registered Successfully!", http.StatusOK, user)

}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteJsonError(w, "invalid JSON request", http.StatusBadRequest)
		return
	}

	user, token, err := h.userService.Login(
		r.Context(),
		req.Email,
		req.Password,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserInput) {
			response.WriteJsonError(w, err.Error(), http.StatusBadRequest)
			return
		}

    var validationErr validation.ValidationError

    if errors.As(err, &validationErr) {
        response.WriteJsonError(
            w,
            validationErr.Message,
            http.StatusBadRequest,
        )
        return
    }

		response.WriteJsonError(w, "login failed", http.StatusInternalServerError)
		return
	}

	responses := struct {
		Name      string    `json:"name"`
		Email     string    `json:"email"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}{
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusOK)

	// json.NewEncoder(w).Encode(response)
	response.WriteJsonAuthSucess(w,"Login Successfully!", http.StatusOK, token,responses)
}
