package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go_task_api/internal/cli"
	"go_task_api/internal/model"
	"net/http"
	"net/url"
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

	if args[0] == "--help" || args[0] == "-h" {
		showHelp()
		return
	}

	switch command {
	case "login":
		login()

	case "task":
		handleTasks(args[1:])

	case "logout":
		logout()

	case "config":
		handleConfig(args[1:])

	default:
		fmt.Println("Unknown command:", command)
	}
}

func handleConfig(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: go-task-cli config <set-url|show>")
		return
	}

	switch args[0] {
	case "set-url":
		if len(args) < 2 {
			fmt.Println("Usage: go-task-cli config set-url <url>")
			return
		}

		err := setAPIURL(args[1])
		if err != nil {
			fmt.Println("Error saving API URL:", err)
			return
		}

		fmt.Println("API URL updated successfully!")

	case "show":
		fmt.Println("Current API URL:", getAPIURL())

	default:
		fmt.Println("Unknown config command")
	}
}

func setAPIURL(url string) error {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	appDir := filepath.Join(configDir, "go-task-cli")

	err = os.MkdirAll(appDir, 0700)
	if err != nil {
		return err
	}

	urlPath := filepath.Join(appDir, "api_url")

	err = os.WriteFile(urlPath, []byte(url), 0600)
	if err != nil {
		return err
	}

	return nil
}

func getAPIURL() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "http://localhost:8080"
	}

	urlPath := filepath.Join(configDir, "go-task-cli", "api_url")

	data, err := os.ReadFile(urlPath)
	if err != nil {
		return "http://localhost:8080"
	}

	apiURL := strings.TrimSpace(string(data))

	if apiURL == "" {
		return "http://localhost:8080"
	}

	return apiURL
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
		getAPIURL()+"/login",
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
		listTasks(args[1:])

	case "add":
		addTask()

	case "update":
		if len(args) < 2 {
			fmt.Println("Usage: go-task-cli tasks update <task_id>")
			return
		}

		// taskID, err := strconv.Atoi(args[1])
		// if err != nil || taskID <= 0 {
		// 	fmt.Println("Invalid task ID")
		// 	return
		// }

		updateTask(args[1])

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

func listTasks(args []string) {
	limit := ""
	offset := ""

	// Read command-line arguments
	for i := 0; i < len(args); i++ {

		switch args[i] {

		case "--limit":
			if i+1 >= len(args) {
				fmt.Println("Please provide a value for --limit")
				return
			}

			value, err := strconv.Atoi(args[i+1])
			if err != nil || value <= 0 {
				fmt.Println("Limit must be a positive number")
				return
			}

			limit = args[i+1]
			i++

		case "--offset":
			if i+1 >= len(args) {
				fmt.Println("Please provide a value for --offset")
				return
			}

			value, err := strconv.Atoi(args[i+1])
			if err != nil || value < 0 {
				fmt.Println("Offset must be zero or a positive number")
				return
			}

			offset = args[i+1]
			i++

		default:
			fmt.Println("Unknown option:", args[i])
			return
		}
	}

	// Get authentication token
	token, err := getToken()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Create API client
	client := cli.NewClient(getAPIURL(), token)

	// Build query parameters
	query := url.Values{}

	if limit != "" {
		query.Set("limit", limit)
	}

	if offset != "" {
		query.Set("offset", offset)
	}

	path := "/tasks"

	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	// Send GET request
	resp, err := client.Do(
		http.MethodGet,
		path,
		nil,
	)

	if err != nil {
		fmt.Println("Error fetching tasks:", err)
		return
	}

	defer resp.Body.Close()

	// Decode API response
	var result struct {
		Status  int                    `json:"status"`
		Message string                 `json:"message"`
		Data    model.TaskListResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Println("Unable to read API response:", err)
		return
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Println("Failed to fetch tasks:", result.Message)
		return
	}

	// Display dashboard
	fmt.Println("\nTask Dashboard")
	fmt.Println("----------------------")
	fmt.Println("Completed:", result.Data.Dashboard.Completed)
	fmt.Println("Pending:", result.Data.Dashboard.Pending)
	fmt.Println("Upcoming Reminders:", result.Data.Dashboard.UpcomingReminders)
	fmt.Println("Overdue Reminders:", result.Data.Dashboard.OverdueReminders)

	// Display tasks
	fmt.Println("\nTasks")
	fmt.Println("----------------------")

	for _, task := range result.Data.Tasks {
		fmt.Printf("\nID: %d\n", task.ID)
		fmt.Println("Title:", task.Title)
		fmt.Println("Description:", task.Description)
		fmt.Println("Completed:", task.Completed)
		fmt.Println("Remainder at:", task.RemainderAt)
	}
}

func addTask() {
	reader := bufio.NewReader(os.Stdin)

	// Get task title
	fmt.Print("Enter task title: ")
	title, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading title:", err)
		return
	}

	title = strings.TrimSpace(title)

	if title == "" {
		fmt.Println("Title cannot be empty")
		return
	}

	// Get task description
	fmt.Print("Enter description: ")
	description, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading description:", err)
		return
	}

	description = strings.TrimSpace(description)

	// Prepare request body
	task := struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}{
		Title:       title,
		Description: description,
	}

	requestBody, err := json.Marshal(task)
	if err != nil {
		fmt.Println("Error preparing task:", err)
		return
	}

	// Get authentication token
	token, err := getToken()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Create API client
	client := cli.NewClient(getAPIURL(), token)

	// Send POST request
	resp, err := client.Do(
		http.MethodPost,
		"/tasks",
		requestBody,
	)
	if err != nil {
		fmt.Println("Error creating task:", err)
		return
	}
	defer resp.Body.Close()

	// Handle API response
	var result struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Println("Task API response could not be read")
		return
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Println("Failed to create task:", result.Message)
		return
	}

	fmt.Println("\nTask created successfully!")
	fmt.Println("Title:", title)
}

func updateTask(taskID string) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter completion status (true/false): ")

	statusInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading status:", err)
		return
	}

	statusInput = strings.TrimSpace(statusInput)

	// Validate status
	completed, err := strconv.ParseBool(statusInput)
	if err != nil {
		fmt.Println("Invalid status. Please enter true or false.")
		return
	}

	// Prepare JSON request body
	task := struct {
		Completed bool `json:"completed"`
	}{
		Completed: completed,
	}

	jsonData, err := json.Marshal(task)
	if err != nil {
		fmt.Println("Error preparing request:", err)
		return
	}

	// Get authentication token
	token, err := getToken()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Create API client
	client := cli.NewClient(getAPIURL(), token)

	// Send PUT request
	resp, err := client.Do(
		http.MethodPut,
		"/tasks/"+taskID,
		jsonData,
	)
	if err != nil {
		fmt.Println("Error updating task:", err)
		return
	}
	defer resp.Body.Close()

	// Handle response
	var result struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Println("Unable to read API response")
		return
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Println("Failed to update task:", result.Message)
		return
	}

	fmt.Println("\nTask status updated successfully!")
	fmt.Println("Completed:", completed)
}

func deleteTask(taskID string) {
	// Get saved JWT
	token, err := getToken()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Create API client
	client := cli.NewClient(getAPIURL(), token)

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

func showHelp() {
	fmt.Print(`
Go Task CLI

Usage:
  go-task-cli <command>

Commands:
  login                   Login to your account
  logout                  Logout from your account
  tasks add               Create a new task
  tasks list              List all tasks
  tasks update <id>       Update task status
  tasks delete <id>       Delete a task

Task List Options:
  --limit <number>        Limit the number of tasks
  --offset <number>       Skip the specified number of tasks
  --status <status>       Filter by completed or pending

Examples:
  go-task-cli login
  go-task-cli logout
  go-task-cli tasks add
  go-task-cli tasks list
  go-task-cli tasks list --limit 5
  go-task-cli tasks list --status completed
  go-task-cli tasks list --status pending
  go-task-cli tasks update 10
  go-task-cli tasks delete 10
`)
}
