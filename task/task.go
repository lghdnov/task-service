package task

import "context"

type Task struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
	CreatedOn   int64  `json:"created_on,omitempty"`
	Priority    int32  `json:"priority"`
}

type Service interface {
	Create(ctx context.Context, task Task) (string, error)
	GetByID(ctx context.Context, id string) (Task, error)
	MarkDone(ctx context.Context, id string) error
}

type Repository interface {
	CreateTask(ctx context.Context, task Task) error
	GetTaskByID(ctx context.Context, id string) (Task, error)
	MarkTaskDone(ctx context.Context, id string) error
}
