package main

import (
	"fmt"
	"log"
	"net/http"

	"go_task_api/internal/database"
	"go_task_api/internal/handler"
	"go_task_api/internal/middleware"
	"go_task_api/internal/repository"
	"go_task_api/internal/service"
)

func main() {

	fmt.Println("Task Api Building.....")

	db, err := database.NewPostgresDb()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("DB Connected Sucessfully..")

	// task dependency injection

	taskRepository := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepository)
	taskHandler := handler.NewTaskHandler(taskService)

	// user dependency injection

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	mux := http.NewServeMux()

	// task api

	mux.Handle("POST /tasks", middleware.AuthMiddleware(http.HandlerFunc(taskHandler.CreateTask)))
	// mux.HandleFunc("GET /tasks", taskHandler.GetAllTasks)
	mux.Handle("GET /tasks", middleware.AuthMiddleware(http.HandlerFunc(taskHandler.GetAllTasks)))
	mux.Handle("GET /tasks/{id}", middleware.AuthMiddleware(http.HandlerFunc(taskHandler.GetTaskById)))
	mux.Handle("DELETE /tasks/{id}", middleware.AuthMiddleware(http.HandlerFunc(taskHandler.DeleteTaskById)))
	mux.Handle("PUT /tasks/{id}", middleware.AuthMiddleware(http.HandlerFunc(taskHandler.UpdateTaskById)))

	// user api

	mux.HandleFunc("POST /register", userHandler.Register)
	mux.HandleFunc("POST /login", userHandler.Login)

	log.Println("Server is Running on : 8080")

	err = http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}

}
