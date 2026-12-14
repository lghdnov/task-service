package repository

import (
	"context"
	"sync"

	"example.com/task-service/task"
)

type memoryRepo struct {
	mu     sync.RWMutex
	tasks  map[string]task.Task
}

func NewMemoryRepository() task.Repository {
	return &memoryRepo{
		tasks: make(map[string]task.Task),
	}
}

func (r *memoryRepo) CreateTask(ctx context.Context, t task.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[t.ID] = t
	return nil
}

func (r *memoryRepo) GetTaskByID(ctx context.Context, id string) (task.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tasks[id]
	if !ok {
		return task.Task{}, task.ErrTaskNotFound
	}
	return t, nil
}

func (r *memoryRepo) MarkTaskDone(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return task.ErrTaskNotFound
	}
	t.Done = true
	r.tasks[id] = t
	return nil
}
