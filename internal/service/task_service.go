package service

import (
	"context"
	"go_task_api/internal/model"
	"go_task_api/internal/repository"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{
		repo : repo,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, userId int64, title string, description string) (*model.Task, error) {

	task, err := s.repo.CreateTask(ctx, userId, title, description)

	if err!= nil {
		return nil, err
	}

	return task, nil

}

func (s *TaskService) GetAllTasks(ctx context.Context, userId int64) ([]model.Task, error) {
	tasks, err := s.repo.GetAllTasks(ctx, userId)

	if err != nil {
		return nil, err
	}

	return tasks, nil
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
	status, err := s.repo.UpdateTaskById(ctx, task, userId)

	if err != nil {
		return "", err
	}

	return status, nil
}

