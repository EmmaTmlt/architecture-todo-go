package task

import (
	"context"
	"fmt"
	"time"

	"uuid"

	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/task"
)

type updateTaskRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (task.Task, error)
	Update(ctx context.Context, task task.Task) error
}

type UpdateTaskUseCase struct {
	repository updateTaskRepository
}

func NewUpdateTaskUseCase(repository updateTaskRepository) *UpdateTaskUseCase {
	return &UpdateTaskUseCase{repository: repository}
}

type UpdateTaskInput struct {
	ID          uuid.UUID
	Name        *string
	Description *string
	Status      *string
}

func (u *UpdateTaskUseCase) UpdateTask(ctx context.Context, input UpdateTaskInput) (task.Task, error) {
	existing, err := u.repository.FindByID(ctx, input.ID)
	if err != nil {
		return task.Task{}, fmt.Errorf("finding task: %w", err)
	}

	if input.Name != nil {
		existing.Name, err = task.ParseName(*input.Name)
		if err != nil {
			return task.Task{}, err
		}
	}
	if input.Description != nil {
		existing.Description = *input.Description
	}
	if input.Status != nil {
		existing.Status, err = task.ParseStatus(*input.Status)
		if err != nil {
			return task.Task{}, err
		}
	}
	existing.UpdatedAt = time.Now()

	if err := u.repository.Update(ctx, existing); err != nil {
		return task.Task{}, fmt.Errorf("updating task: %w", err)
	}

	return existing, nil
}
