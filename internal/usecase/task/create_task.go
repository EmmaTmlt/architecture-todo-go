package task

import (
	"context"
	"fmt"

	"uuid"

	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/task"
)

type createTaskRepository interface {
	Create(ctx context.Context, task task.Task) (task.Task, error)
}

type CreateTaskUseCase struct {
	repository createTaskRepository
}

func NewCreateTaskUseCase(repository createTaskRepository) *CreateTaskUseCase {
	return &CreateTaskUseCase{repository: repository}
}

type CreateTaskInput struct {
	UserID      uuid.UUID
	Name        string
	Description string
}

func (u *CreateTaskUseCase) CreateTask(ctx context.Context, input CreateTaskInput) (task.Task, error) {
	newTask, err := task.NewTask(input.UserID, input.Name, input.Description)
	if err != nil {
		return task.Task{}, err
	}

	created, err := u.repository.Create(ctx, newTask)
	if err != nil {
		return task.Task{}, fmt.Errorf("saving task: %w", err)
	}

	return created, nil
}
