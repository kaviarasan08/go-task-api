package main

import (
	"net/http"
	"os"

	"go_task_api/internal/database"
	"go_task_api/internal/handler"
	"go_task_api/internal/logger"
	"go_task_api/internal/metrics"
	"go_task_api/internal/middleware"
	"go_task_api/internal/repository"
	"go_task_api/internal/service"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	appLogger := logger.New(false)
	appLogger.Info("Task Api is Building.......")

	// Initialize Prometheus metrics
	appMetrics := metrics.NewMetrics()

	db, err := database.NewPostgresDb()
	if err != nil {
		appLogger.Error("DB is not connected", "error", err)
		os.Exit(1)
	}
	appLogger.Info("DB Connected Successfully..")

	// Task dependency injection
	taskRepository := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepository, appLogger)
	taskHandler := handler.NewTaskHandler(taskService, appLogger)

	// User dependency injection
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, appLogger)
	userHandler := handler.NewUserHandler(userService)

	mux := http.NewServeMux()

	authMiddleware := middleware.AuthMiddleware(appLogger)
	metricsMiddleware := middleware.MetricsMiddleware(appMetrics)

	// Task API
	mux.Handle("POST /tasks",
		metricsMiddleware(authMiddleware(http.HandlerFunc(taskHandler.CreateTask))))

	mux.Handle("GET /tasks",
		metricsMiddleware(authMiddleware(http.HandlerFunc(taskHandler.GetAllTasks))))

	mux.Handle("GET /tasks/{id}",
		metricsMiddleware(authMiddleware(http.HandlerFunc(taskHandler.GetTaskById))))

	mux.Handle("DELETE /tasks/{id}",
		metricsMiddleware(authMiddleware(http.HandlerFunc(taskHandler.DeleteTaskById))))

	mux.Handle("PUT /tasks/{id}",
		metricsMiddleware(authMiddleware(http.HandlerFunc(taskHandler.UpdateTaskById))))

	// User API
	mux.Handle("POST /register",
		metricsMiddleware(http.HandlerFunc(userHandler.Register)))

	mux.Handle("POST /login",
		metricsMiddleware(http.HandlerFunc(userHandler.Login)))

	// Prometheus metrics endpoint
	mux.Handle("GET /metrics",
		promhttp.HandlerFor(
			appMetrics.Registry,
			promhttp.HandlerOpts{},
		),
	)

	// Logging middleware
	loggingHandler := middleware.LoggingMiddleware(appLogger)
	handler := loggingHandler(mux)

	appLogger.Info("Server is Running on :8080")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		appLogger.Error("Server is Not Running on :8080", "error", err)
		os.Exit(1)
	}
}
