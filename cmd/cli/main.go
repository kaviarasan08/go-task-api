package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go_task_api/internal/cli"
	"go_task_api/internal/model"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

func main() {
	execute(os.Args[1:])
}

func execute(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: go-task-cli <command>")
		return
	}

	command := args[0]

	switch command {
	case "login":
		login()

	case "task":
		handleTasks(args[1:])

	case "logout":
		logout()

	default:
		fmt.Println("Unknown command:", command)
	}
}

func logout() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		fmt.Println("Failed to get config directory:", err)
		return
	}

	tokenPath := filepath.Join(configDir, "go-task-cli", "token")

	err = os.Remove(tokenPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("You are already logged out.")
			return
		}

		fmt.Println("Failed to logout:", err)
		return
	}

	fmt.Println("Logged out successfully!")
}

// login

func saveToken(token string) error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	appDir := filepath.Join(configDir, "go-task-cli")

	if err := os.MkdirAll(appDir, 0700); err != nil {
		return err
	}

	tokenPath := filepath.Join(appDir, "token")

	return os.WriteFile(tokenPath, []byte(token), 0600)
}

func getToken() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	tokenPath := filepath.Join(configDir, "go-task-cli", "token")

	token, err := os.ReadFile(tokenPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("not logged in. Please run 'go-task-cli login'")
		}
		return "", err
	}

	return strings.TrimSpace(string(token)), nil
}

func login() {
	reader := bufio.NewReader(os.Stdin)

	// Get email
	fmt.Print("Email: ")
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)

	// Get password without displaying it
	fmt.Print("Password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	if err != nil {
		fmt.Println("Failed to read password:", err)
		return
	}

	// Prepare request data
	loginData := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{
		Email:    email,
		Password: string(password),
	}

	jsonData, err := json.Marshal(loginData)
	if err != nil {
		fmt.Println("Failed to prepare login request:", err)
		return
	}

	// Create HTTP request
	req, err := http.NewRequest(
		http.MethodPost,
		"http://localhost:8080/login",
		bytes.NewReader(jsonData),
	)
	if err != nil {
		fmt.Println("Failed to create request:", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	// Send request
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Login request failed:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Login failed. HTTP status:", resp.Status)
		return
	}

	// Decode API response
	var result struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Token   string `json:"token"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Println("Failed to decode response:", err)
		return
	}

	if result.Token == "" {
		fmt.Println("Login failed: token not received")
		return
	}

	// Save JWT
	if err := saveToken(result.Token); err != nil {
		fmt.Println("Failed to save token:", err)
		return
	}

	fmt.Println(result.Message)
	fmt.Println("Token saved successfully!")
}

func handleTasks(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: go-task-cli tasks <list|add|update|delete>")
		return
	}

	action := args[0]

	switch action {
	case "list":
		listTasks()

	case "add":
		addTask()

	case "update":
		if len(args) < 2 {
			fmt.Println("Usage: go-task-cli tasks update <task_id>")
			return
		}

		taskID, err := strconv.Atoi(args[1])
		if err != nil || taskID <= 0 {
			fmt.Println("Invalid task ID")
			return
		}

		updateTask(taskID)

	case "delete":
		if len(args) < 2 {
			fmt.Println("Usage: go-task-cli tasks delete <task_id>")
			return
		}

		// taskID, err := strconv.Atoi(args[1])
		taskID := args[1]
		// if err != nil || taskID <= 0 {
		// 	fmt.Println("Invalid task ID")
		// 	return
		// }

		deleteTask(taskID)

	default:
		fmt.Println("Unknown task action:", action)
	}
}

func listTasks() {
	// 1. Read saved JWT
	token, err := getToken()
	if err != nil {
		fmt.Println(err)
		return
	}

	// 2. Create reusable API client
	client := cli.NewClient("http://localhost:8080", token)

	// 3. Send GET request
	resp, err := client.Do(http.MethodGet, "/tasks", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Failed to fetch tasks:", resp.Status)
		return
	}

	// 4. Decode JSON response
	var result struct {
		Status  int                    `json:"status"`
		Message string                 `json:"message"`
		Data    model.TaskListResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Println("Failed to decode tasks:", err)
		return
	}

	// 5. Display tasks
	if len(result.Data.Tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	// Display dashboard counts
	dashboard := result.Data.Dashboard

	fmt.Println("\n========== TASK DASHBOARD ==========")
	fmt.Printf("Completed Tasks        : %d\n", dashboard.Completed)
	fmt.Printf("Pending Tasks          : %d\n", dashboard.Pending)
	fmt.Printf("Upcoming Reminders     : %d\n", dashboard.UpcomingReminders)
	fmt.Printf("Overdue Reminders      : %d\n", dashboard.OverdueReminders)
	fmt.Println("====================================")

	fmt.Println("\nYour Tasks")
	fmt.Println("----------------------------------------")

	for _, task := range result.Data.Tasks {
		fmt.Printf("ID: %d\n", task.ID)
		fmt.Printf("Title: %s\n", task.Title)
		fmt.Printf("Description: %s\n", task.Description)
		fmt.Printf("Completed: %t\n", task.Completed)
		fmt.Println("----------------------------------------")
	}
}

func addTask() {
	fmt.Println("Add task selected")
}

func updateTask(taskID int) {
	fmt.Println("Update task ID:", taskID)
}

func deleteTask(taskID string) {
	// Get saved JWT
	token, err := getToken()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Create API client
	client := cli.NewClient("http://localhost:8080", token)

	// Send DELETE request
	resp, err := client.Do(
		http.MethodDelete,
		"/tasks/"+taskID,
		nil,
	)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode != http.StatusOK {
		fmt.Println("Failed to delete task:", resp.Status)
		return
	}

	fmt.Println("Task deleted successfully!")
}
