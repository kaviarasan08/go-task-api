package main

import (
	"net/http"
	"os"

	"go_task_api/internal/database"
	"go_task_api/internal/handler"
	"go_task_api/internal/logger"
	"go_task_api/internal/middleware"
	"go_task_api/internal/repository"
	"go_task_api/internal/service"
)

func main() {

	appLogger := logger.New(false)

	appLogger.Info("Task Api is Building.......")

	db, err := database.NewPostgresDb()

	if err != nil {
		appLogger.Error("DB is not conneccted ", "error", err)
		os.Exit(1)
	}

	appLogger.Info("DB Connected Sucessfully..")

	// task dependency injection

	taskRepository := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepository, appLogger)
	taskHandler := handler.NewTaskHandler(taskService, appLogger)

	// user dependency injection

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, appLogger)
	userHandler := handler.NewUserHandler(userService)

	mux := http.NewServeMux()
	authMiddleware := middleware.AuthMiddleware(appLogger)

	// Task API
	mux.Handle("POST /tasks", authMiddleware(http.HandlerFunc(taskHandler.CreateTask)))
	mux.Handle("GET /tasks", authMiddleware(http.HandlerFunc(taskHandler.GetAllTasks)))
	mux.Handle("GET /tasks/{id}", authMiddleware(http.HandlerFunc(taskHandler.GetTaskById)))
	mux.Handle("DELETE /tasks/{id}", authMiddleware(http.HandlerFunc(taskHandler.DeleteTaskById)))
	mux.Handle("PUT /tasks/{id}", authMiddleware(http.HandlerFunc(taskHandler.UpdateTaskById)))

	// user api
	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)

	// logger
	loggingHandler := middleware.LoggingMiddleware(appLogger)
	handler := loggingHandler(mux)

	appLogger.Info("Server is Running on : 8080")

	err = http.ListenAndServe(":8080", handler)

	if err != nil {
		appLogger.Error("Server is Not Running on : 8080", "error", err)
		os.Exit(1)
	}

}
