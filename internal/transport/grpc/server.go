package grpctransport

import (
	"context"
	"errors"

	taskv1 "github.com/safarov-nm/go-task-tracker/gen/task/v1"
	"github.com/safarov-nm/go-task-tracker/internal/repository"
	"github.com/safarov-nm/go-task-tracker/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	taskv1.UnimplementedTaskServiceServer
	svc *service.TaskService
}

func NewServer(svc *service.TaskService) *Server {
	return &Server{svc: svc}
}

func (s *Server) CreateTask(ctx context.Context, req *taskv1.CreateTaskRequest) (*taskv1.Task, error) {
	t, err := s.svc.Create(ctx, req.GetTitle(), req.GetDescription())
	if err != nil {
		return nil, mapError(err)
	}
	return toProto(t), nil
}

func (s *Server) GetTask(ctx context.Context, req *taskv1.GetTaskRequest) (*taskv1.Task, error) {
	t, err := s.svc.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, mapError(err)
	}
	return toProto(t), nil
}

func (s *Server) ListTasks(ctx context.Context, _ *taskv1.ListTasksRequest) (*taskv1.ListTasksResponse, error) {
	items, err := s.svc.List(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	out := &taskv1.ListTasksResponse{Tasks: make([]*taskv1.Task, 0, len(items))}
	for _, t := range items {
		out.Tasks = append(out.Tasks, toProto(t))
	}
	return out, nil
}

func (s *Server) UpdateTask(ctx context.Context, req *taskv1.UpdateTaskRequest) (*taskv1.Task, error) {
	t, err := s.svc.Update(ctx, req.GetId(), req.GetTitle(), req.GetDescription())
	if err != nil {
		return nil, mapError(err)
	}
	return toProto(t), nil
}

func (s *Server) CompleteTask(ctx context.Context, req *taskv1.CompleteTaskRequest) (*taskv1.Task, error) {
	t, err := s.svc.Complete(ctx, req.GetId())
	if err != nil {
		return nil, mapError(err)
	}
	return toProto(t), nil
}

func (s *Server) DeleteTask(ctx context.Context, req *taskv1.DeleteTaskRequest) (*taskv1.DeleteTaskResponse, error) {
	if err := s.svc.Delete(ctx, req.GetId()); err != nil {
		return nil, mapError(err)
	}
	return &taskv1.DeleteTaskResponse{Success: true}, nil
}

func toProto(t repository.Task) *taskv1.Task {
	return &taskv1.Task{
		Id:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Completed:   t.Completed,
		CreatedAt:   t.CreatedAt,
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
