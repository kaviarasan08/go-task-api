package service

import (
	"context"
	"go_task_api/internal/model"
	"go_task_api/internal/repository"
	"go_task_api/internal/validation"
	"time"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{
		repo : repo,
	}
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

	if err!= nil {
		return nil, err
	}

	return task, nil

}

func (s *TaskService) GetAllTasks(ctx context.Context, userId int64, limit, offset int, search string, completed *bool) (*model.TaskListResponse, error) {
	
	if limit < 0 || limit > 100 {
		return nil, validation.ValidationError{Message: "Limit should be postive or less than 100"}
	}

	if offset < 0 {
		return nil, validation.ValidationError{Message: "Offset should be greater than 0"}
	}

	if len(search) >0 {
		err := validation.ValidateLength("search", search, 1, 100)
		if err != nil {
			return nil, err
		}
	}
	
	tasks, err := s.repo.GetAllTasks(ctx, userId, limit, offset, search, completed)

	if err != nil {
		return nil, err
	}

	// return tasks, nil
	dashboard, err := s.repo.GetTaskDashboard(ctx, userId)
    if err != nil {
        return nil, err
    }

    return &model.TaskListResponse{
        Tasks:     tasks,
        Dashboard: *dashboard,
    }, nil
}

func (s *TaskService) GetTaskById(ctx context.Context, id int, userId int64) (*model.Task, error) {
	task, err := s.repo.GetTaskById(ctx, id, userId)

	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) DeleteTaskById(ctx context.Context, id int, userId int64) (string, error) {
	status, err := s.repo.DeleteTaskById(ctx, id, userId)

	if err != nil {
		return "", err
	}

	return status, nil
}

func (s *TaskService) UpdateTaskById(ctx context.Context, task model.Task, userId int64) (string, error) {

			err := validation.ValidateLength("title", task.Title, 4, 100)
		if err != nil {
		return "", err
		}

		if len(task.Description) > 0 {
			err = validation.ValidateLength("description", task.Description, 4, 1000)
		if err != nil {
		return "", err
		}
		}

	err = validation.ValidateTimestamp(task.RemainderAt)
			if err != nil {
				return "", err
			}

	status, err := s.repo.UpdateTaskById(ctx, task, userId)

	if err != nil {
		return "", err
	}

	return status, nil
}

