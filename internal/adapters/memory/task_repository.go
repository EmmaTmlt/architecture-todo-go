package memory

import (
	"context"
	"sync"

	"uuid"

	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/task"
)

type TaskRepository struct {
	mu    sync.RWMutex
	tasks map[uuid.UUID]task.Task
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{tasks: make(map[uuid.UUID]task.Task)}
}

func (r *TaskRepository) Create(ctx context.Context, t task.Task) (task.Task, error) {
	err := ctx.Err()
	if err != nil {
		return task.Task{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks[t.ID] = t
	return t, nil
}

func (r *TaskRepository) Update(ctx context.Context, t task.Task) error {
	err := ctx.Err()
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.tasks[t.ID]
	if !ok {
		return task.ErrNotFound
	}
	r.tasks[t.ID] = t
	return nil
}

func (r *TaskRepository) FindByID(ctx context.Context, id uuid.UUID) (task.Task, error) {
	err := ctx.Err()
	if err != nil {
		return task.Task{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.tasks[id]
	if !ok {
		return task.Task{}, task.ErrNotFound
	}
	return t, nil
}

func (r *TaskRepository) Search(ctx context.Context, filter task.SearchFilter) ([]task.Task, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	tasks := []task.Task{}
	for _, t := range r.tasks {
		if filter.Name != nil && t.Name != *filter.Name {
			continue
		}
		if filter.Status != nil && t.Status != *filter.Status {
			continue
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}
