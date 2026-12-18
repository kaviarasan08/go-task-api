package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go_task_api/internal/middleware"
	"go_task_api/internal/response"
	"go_task_api/internal/service"
	"go_task_api/internal/validation"
)

type TaskHandler struct {
	service *service.TaskService
	logger  *slog.Logger
}

func NewTaskHandler(service *service.TaskService, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{
		service: service,
		logger:  logger,
	}
}

type createTaskRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	RemainderAt *time.Time `json:"remainder_at"`
}

type updateTaskRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Completed   *bool      `json:"completed"`
	RemainderAt *time.Time `json:"remainder_at"`
}

type deleteTaskRepsonse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {

	var req createTaskRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		// response.WriteJsonError(w, "Invalid Request", http.StatusBadRequest) // sends error repsonse
		response.WriteJsonError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	// if strings.TrimSpace(req.Title) == "" {
	// 	// response.WriteJsonError(w, "title cannot be Empty", http.StatusBadRequest)
	// 	response.WriteJsonError(w, "title cannot be Empty", http.StatusBadRequest)
	// 	return
	// }

	userId, ok := middleware.GetUserId(r.Context())
	if !ok {
		h.logger.Warn("Unauthorized request", "method", r.Method, "path", r.URL.Path)
		response.WriteJsonError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	task, err := h.service.CreateTask(r.Context(), userId, req.Title, req.Description, req.RemainderAt)

	if err != nil {
		var validationErr validation.ValidationError

		if errors.As(err, &validationErr) {
			response.WriteJsonError(
				w,
				validationErr.Message,
				http.StatusBadRequest,
			)
			return
		}
		response.WriteJsonError(w, err.Error(), http.StatusInternalServerError)
		// response.WriteJsonError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusCreated)
	// // Header → status code → body  remmeber this order
	// json.NewEncoder(w).Encode(task)
	response.WriteJsonSucess(w, "Task Created Sucessfully!", http.StatusCreated, task)

}

func (h *TaskHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {

	var completedBool *bool
	userId, ok := middleware.GetUserId(r.Context())

	if !ok {
		h.logger.Warn("Unauthorized request", "method", r.Method, "path", r.URL.Path)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	search := r.URL.Query().Get("search")
	completedStr := r.URL.Query().Get("completed")

	limit, err := strconv.Atoi(limitStr)

	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)

	if err != nil || offset < 0 {
		offset = 0
	}

	if completedStr != "" {
		value, err := strconv.ParseBool(completedStr)
		if err != nil {
			response.WriteJsonError(w, "Invalid Completed Value", http.StatusBadRequest)
			return
		}
		completedBool = &value
	}

	// TODO: search sql injection or search limit need to add

	tasks, err := h.service.GetAllTasks(r.Context(), userId, limit, offset, search, completedBool)

	if err != nil {
		var validationErr validation.ValidationError

		if errors.As(err, &validationErr) {
			response.WriteJsonError(
				w,
				validationErr.Message,
				http.StatusBadRequest,
			)
			return
		}

		response.WriteJsonError(w, "Internal server error", http.StatusInternalServerError)
		// log.Fatal(err)
		return
	}

	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusOK)

	// json.NewEncoder(w).Encode(tasks)
	response.WriteJsonSucess(w, "Success!", http.StatusOK, tasks)
}

func (h *TaskHandler) GetTaskById(w http.ResponseWriter, r *http.Request) {

	rawId := r.PathValue("id")

	id, err := strconv.Atoi(rawId)

	if err != nil || id <= 0 {
		response.WriteJsonError(w, "Invalid Task Id", http.StatusBadRequest)
		return
	}

	userId, ok := middleware.GetUserId(r.Context())
	if !ok {
		h.logger.Warn("Unauthorized request", "method", r.Method, "path", r.URL.Path)
		response.WriteJsonError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	task, err := h.service.GetTaskById(r.Context(), id, userId)

	if errors.Is(err, sql.ErrNoRows) {
		response.WriteJsonError(w, "Task not found", http.StatusNotFound)
		return
	}

	if err != nil {
		response.WriteJsonError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusOK)

	// json.NewEncoder(w).Encode(task)
	response.WriteJsonSucess(w, "Success!", http.StatusOK, task)

}

func (h *TaskHandler) DeleteTaskById(w http.ResponseWriter, r *http.Request) {
	var dResponse deleteTaskRepsonse

	rawId := r.PathValue("id")

	id, err := strconv.Atoi(rawId)

	if err != nil || id <= 0 {
		response.WriteJsonError(w, "Invalid Task Id", http.StatusBadRequest)
		return
	}

	userId, ok := middleware.GetUserId(r.Context())
	if !ok {
		h.logger.Warn("Unauthorized request", "method", r.Method, "path", r.URL.Path)
		response.WriteJsonError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	status, err := h.service.DeleteTaskById(r.Context(), id, userId)

	if errors.Is(err, sql.ErrNoRows) {
		response.WriteJsonError(w, "Task not found", http.StatusNotFound)
		return
	}

	if err != nil {
		response.WriteJsonError(w, "Failed to delete task", http.StatusInternalServerError)
		return
	}

	dResponse.Message = status
	dResponse.Status = http.StatusOK

	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusOK)

	// json.NewEncoder(w).Encode(dResponse)
	response.WriteJsonSucess(w, "Task Deleted Sucessfully!", http.StatusOK, nil)

}

func (h *TaskHandler) UpdateTaskById(w http.ResponseWriter, r *http.Request) {
	var request updateTaskRequest
	var uResponse deleteTaskRepsonse

	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		// response.WriteJsonError(w, "Invalid Request", http.StatusBadRequest) // sends error repsonse
		response.WriteJsonError(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	rawId := r.PathValue("id")

	id, err := strconv.Atoi(rawId)

	if err != nil || id <= 0 {
		response.WriteJsonError(w, "Invalid Task Id", http.StatusBadRequest)
		return
	}

	if request.Title == nil && request.Description == nil && request.Completed == nil && request.RemainderAt == nil {
		response.WriteJsonError(w, "At least one field is required", http.StatusBadRequest)
		return
	}

	if request.Title != nil && strings.TrimSpace(*request.Title) == "" {
		response.WriteJsonError(w, "Title cannot be empty", http.StatusBadRequest)
		return
	}

	userId, ok := middleware.GetUserId(r.Context())
	if !ok {
		h.logger.Warn("Unauthorized request", "method", r.Method, "path", r.URL.Path)
		response.WriteJsonError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	status, err := h.service.UpdateTaskById(r.Context(), id, userId, request.Title, request.Description, request.Completed, request.RemainderAt)

	if errors.Is(err, sql.ErrNoRows) {
		response.WriteJsonError(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		// http.Error(w, err.Error(), http.StatusAlreadyReported)
		var validationErr validation.ValidationError
		if errors.As(err, &validationErr) {
			response.WriteJsonError(
				w,
				validationErr.Message,
				http.StatusBadRequest,
			)
			return
		}
		response.WriteJsonError(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	uResponse.Message = status
	uResponse.Status = http.StatusOK

	// w.Header().Set("Content-Type", "application/json")
	// w.WriteHeader(http.StatusOK)

	// json.NewEncoder(w).Encode(uResponse)
	response.WriteJsonSucess(w, "Task Updated Sucessfully!", http.StatusOK, nil)

}
