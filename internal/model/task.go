package model

import "time"

type Task struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	Completed bool `json:"completed"`
	UserId int64 `json:"user_id"`
	RemainderAt *time.Time `json:"remainder_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TaskDashboard struct {
    Completed         int `json:"completed"`
    Pending           int `json:"pending"`
    UpcomingReminders int `json:"upcoming_reminders"`
    OverdueReminders  int `json:"overdue_reminders"`
}

type TaskListResponse struct {
    Dashboard TaskDashboard `json:"dashboard"`
    Tasks     []Task        `json:"tasks"`
}