package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"go_task_api/internal/model"
	"go_task_api/internal/repository"
	"go_task_api/internal/validation"
)

type TaskService struct {
	repo   *repository.TaskRepository
	logger *slog.Logger
}

func NewTaskService(repo *repository.TaskRepository, logger *slog.Logger) *TaskService {
	return &TaskService{
		repo:   repo,
		logger: logger,
	}
}

func isExpectedTaskError(err error) bool {
	if errors.Is(err, sql.ErrNoRows) {
		return true
	}

	var validationErr validation.ValidationError
	return errors.As(err, &validationErr)
}

func (s *TaskService) CreateTask(ctx context.Context, userId int64, title string, description string, remainder_at *time.Time) (*model.Task, error) {

	err := validation.ValidateLength("title", title, 4, 100)
	if err != nil {
		return nil, err
	}

	if len(description) > 0 {
		err = validation.ValidateLength("description", description, 4, 1000)
		if err != nil {
			return nil, err
		}
	}

	err = validation.ValidateTimestamp(remainder_at)
	if err != nil {
		return nil, err
	}

	task, err := s.repo.CreateTask(ctx, userId, title, description, remainder_at)

	if err != nil {
		if !isExpectedTaskError(err) {
			s.logger.Error("Failed to create task", "user_id", userId, "error", err)
		}
		return nil, err
	}

	s.logger.Info("Task created successfully", "task_id", task.ID, "user_id", userId)

	return task, nil

}

func (s *TaskService) GetAllTasks(ctx context.Context, userId int64, limit, offset int, search string, completed *bool) (*model.TaskListResponse, error) {

	if limit < 0 || limit > 100 {
		return nil, validation.ValidationError{Message: "Limit should be postive or less than 100"}
	}

	if offset < 0 {
		return nil, validation.ValidationError{Message: "Offset should be greater than 0"}
	}

	if len(search) > 0 {
		err := validation.ValidateLength("search", search, 1, 100)
		if err != nil {
			return nil, err
		}
	}

	tasks, err := s.repo.GetAllTasks(ctx, userId, limit, offset, search, completed)

	if err != nil {
		if !isExpectedTaskError(err) {
			s.logger.Error("Failed to retrieve tasks", "user_id", userId, "error", err)
		}
		return nil, err
	}

	// return tasks, nil
	dashboard, err := s.repo.GetTaskDashboard(ctx, userId)
	if err != nil {
		if !isExpectedTaskError(err) {
			s.logger.Error("Failed to retrieve tasks", "user_id", userId, "error", err)
		}
		return nil, err
	}

	s.logger.Debug("Tasks retrieved successfully", "user_id", userId, "count", len(tasks))

	return &model.TaskListResponse{
		Tasks:     tasks,
		Dashboard: *dashboard,
	}, nil
}

func (s *TaskService) GetTaskById(ctx context.Context, id int, userId int64) (*model.Task, error) {
	task, err := s.repo.GetTaskById(ctx, id, userId)

	if err != nil {
		if !isExpectedTaskError(err) {
			s.logger.Error("Failed to retrieve task", "task_id", id, "user_id", userId, "error", err)
		}
		return nil, err
	}

	s.logger.Debug("Task retrieved successfully", "task_id", task.ID, "user_id", userId)

	return task, nil
}

func (s *TaskService) DeleteTaskById(ctx context.Context, id int, userId int64) (string, error) {
	status, err := s.repo.DeleteTaskById(ctx, id, userId)

	if err != nil {
		if !isExpectedTaskError(err) {
			s.logger.Error("Failed to delete task", "task_id", id, "user_id", userId, "error", err)
		}
		return "", err
	}

	s.logger.Info("Task deleted successfully", "task_id", id, "user_id", userId)

	return status, nil
}

func (s *TaskService) UpdateTaskById(ctx context.Context, id int, userId int64, title *string, description *string, completed *bool, remainderAt *time.Time) (string, error) {
	if title != nil {
		err := validation.ValidateLength("title", *title, 4, 100)
		if err != nil {
			return "", err
		}
	}

	if description != nil && len(*description) > 0 {
		err := validation.ValidateLength("description", *description, 4, 1000)
		if err != nil {
			return "", err
		}
	}

	err := validation.ValidateTimestamp(remainderAt)
	if err != nil {
		return "", err
	}

	status, err := s.repo.UpdateTaskById(ctx, id, userId, title, description, completed, remainderAt)

	if err != nil {
		if !isExpectedTaskError(err) {
			s.logger.Error("Failed to update task", "task_id", id, "user_id", userId, "error", err)
		}
		return "", err
	}

	s.logger.Info("Task updated successfully", "task_id", id, "user_id", userId)

	return status, nil
}
