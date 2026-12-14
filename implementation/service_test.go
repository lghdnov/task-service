package implementation

import (
	"context"
	"io"
	"testing"

	"github.com/go-kit/kit/log"

	"example.com/task-service/repository"
	"example.com/task-service/task"
)

func TestTaskLifecycle(t *testing.T) {
	logger := log.NewLogfmtLogger(io.Discard)
	repo := repository.NewMemoryRepository()
	svc := NewService(repo, logger)

	id, err := svc.Create(context.Background(), task.Task{
		Title:       "Изучить Go kit",
		Description: "Пройти лабораторную работу №6",
		Priority:    3,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id == "" {
		t.Fatal("Create: empty id")
	}

	got, err := svc.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Title != "Изучить Go kit" || got.Done || got.Priority != 3 {
		t.Fatalf("unexpected task: %+v", got)
	}

	if err := svc.MarkDone(context.Background(), id); err != nil {
		t.Fatalf("MarkDone: %v", err)
	}
	got, err = svc.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID after MarkDone: %v", err)
	}
	if !got.Done {
		t.Fatal("task must be done after MarkDone")
	}

	if _, err := svc.GetByID(context.Background(), "no-such-id"); err != task.ErrTaskNotFound {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}
}
