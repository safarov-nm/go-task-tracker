package service

import (
	"context"
	"errors"
	"strings"

	"github.com/safarov-nm/go-task-tracker/internal/repository"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = repository.ErrNotFound
)

type TaskStorage interface {
	Create(ctx context.Context, title, description string) (repository.Task, error)
	GetByID(ctx context.Context, id int64) (repository.Task, error)
	List(ctx context.Context) ([]repository.Task, error)
	Update(ctx context.Context, id int64, title, description string) (repository.Task, error)
	Complete(ctx context.Context, id int64) (repository.Task, error)
	Delete(ctx context.Context, id int64) error
}

type TaskService struct {
	repo TaskStorage
}

func NewTaskService(repo TaskStorage) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, title, description string) (repository.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" || len([]rune(title)) > 200 {
		return repository.Task{}, ErrInvalidInput
	}
	return s.repo.Create(ctx, title, strings.TrimSpace(description))
}

func (s *TaskService) GetByID(ctx context.Context, id int64) (repository.Task, error) {
	if id < 1 {
		return repository.Task{}, ErrInvalidInput
	}
	return s.repo.GetByID(ctx, id)
}

func (s *TaskService) List(ctx context.Context) ([]repository.Task, error) {
	return s.repo.List(ctx)
}

func (s *TaskService) Update(ctx context.Context, id int64, title, description string) (repository.Task, error) {
	title = strings.TrimSpace(title)
	if id < 1 || title == "" || len([]rune(title)) > 200 {
		return repository.Task{}, ErrInvalidInput
	}
	return s.repo.Update(ctx, id, title, strings.TrimSpace(description))
}

func (s *TaskService) Complete(ctx context.Context, id int64) (repository.Task, error) {
	if id < 1 {
		return repository.Task{}, ErrInvalidInput
	}
	return s.repo.Complete(ctx, id)
}

func (s *TaskService) Delete(ctx context.Context, id int64) error {
	if id < 1 {
		return ErrInvalidInput
	}
	return s.repo.Delete(ctx, id)
}
