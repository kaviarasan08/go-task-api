package response

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Status int    `json:"status"`
	Error  string `json:"error"`
}

type SucessReponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func WriteJsonError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(ErrorResponse{Error: message, Status: status})

}

func WriteJsonSucess(w http.ResponseWriter, message string, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	s := SucessReponse{Message: message, Status: status, Data: data}

	json.NewEncoder(w).Encode(s)

}

func WriteJsonAuthSucess(w http.ResponseWriter, message string, status int, token string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Token   string `json:"token"`
		Data    any    `json:"user_details"`
	}{
		Status:  status,
		Message: message,
		Token:   token,
		Data:    data,
	})

}
