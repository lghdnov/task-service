package implementation

import (
	"context"
	"time"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"github.com/google/uuid"

	"example.com/task-service/task"
)

type service struct {
	repository task.Repository
	logger     log.Logger
}

func NewService(repo task.Repository, logger log.Logger) task.Service {
	return &service{
		repository: repo,
		logger:     logger,
	}
}

func (s *service) Create(ctx context.Context, t task.Task) (string, error) {
	logger := log.With(s.logger, "method", "Create")
	id := uuid.New().String()
	t.ID = id
	t.Done = false
	t.CreatedOn = time.Now().Unix()
	if err := s.repository.CreateTask(ctx, t); err != nil {
		level.Error(logger).Log("err", err)
		return "", task.ErrCmdRepository
	}
	return id, nil
}

func (s *service) GetByID(ctx context.Context, id string) (task.Task, error) {
	logger := log.With(s.logger, "method", "GetByID")
	t, err := s.repository.GetTaskByID(ctx, id)
	if err != nil {
		level.Error(logger).Log("err", err)
		return t, task.ErrTaskNotFound
	}
	return t, nil
}

func (s *service) MarkDone(ctx context.Context, id string) error {
	logger := log.With(s.logger, "method", "MarkDone")
	if err := s.repository.MarkTaskDone(ctx, id); err != nil {
		level.Error(logger).Log("err", err)
		return task.ErrCmdRepository
	}
	return nil
}
