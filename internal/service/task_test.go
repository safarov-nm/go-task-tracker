package service

import (
	"context"
	"errors"
	"testing"

	"github.com/safarov-nm/go-task-tracker/internal/repository"
)

type mockRepo struct {
	tasks  map[int64]repository.Task
	nextID int64
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		tasks:  make(map[int64]repository.Task),
		nextID: 1,
	}
}

func (m *mockRepo) Create(_ context.Context, title, description string) (repository.Task, error) {
	t := repository.Task{
		ID:          m.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
	}
	m.tasks[m.nextID] = t
	m.nextID++
	return t, nil
}

func (m *mockRepo) GetByID(_ context.Context, id int64) (repository.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return repository.Task{}, repository.ErrNotFound
	}
	return t, nil
}

func (m *mockRepo) List(_ context.Context) ([]repository.Task, error) {
	out := make([]repository.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, t)
	}
	return out, nil
}

func (m *mockRepo) Update(_ context.Context, id int64, title, description string) (repository.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return repository.Task{}, repository.ErrNotFound
	}
	t.Title = title
	t.Description = description
	m.tasks[id] = t
	return t, nil
}

func (m *mockRepo) Complete(_ context.Context, id int64) (repository.Task, error) {
	t, ok := m.tasks[id]
	if !ok {
		return repository.Task{}, repository.ErrNotFound
	}
	t.Completed = true
	m.tasks[id] = t
	return t, nil
}

func (m *mockRepo) Delete(_ context.Context, id int64) error {
	if _, ok := m.tasks[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.tasks, id)
	return nil
}

func TestTaskService_CRUD(t *testing.T) {
	svc := NewTaskService(newMockRepo())
	ctx := context.Background()

	// Ошибка при пустом заголовке
	if _, err := svc.Create(ctx, "   ", "desc"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	// Создание задачи
	created, err := svc.Create(ctx, "Learn gRPC", "Write protobuf contract")
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if created.ID != 1 || created.Completed {
		t.Fatalf("unexpected created task state: %+v", created)
	}

	// Обновление задачи
	updated, err := svc.Update(ctx, created.ID, "Master gRPC", "Add interceptors")
	if err != nil || updated.Title != "Master gRPC" {
		t.Fatalf("unexpected update result: %+v, err: %v", updated, err)
	}

	// Завершение задачи
	completed, err := svc.Complete(ctx, created.ID)
	if err != nil || !completed.Completed {
		t.Fatalf("expected task to be completed, err: %v", err)
	}

	// Удаление задачи и проверка 404
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}
	if _, err := svc.GetByID(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}
