package task

import (
	"context"
	"fmt"

	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/task"
)

type searchTasksRepository interface {
	Search(ctx context.Context, filter task.SearchFilter) ([]task.Task, error)
}

type SearchTasksUseCase struct {
	repository searchTasksRepository
}

func NewSearchTasksUseCase(repository searchTasksRepository) *SearchTasksUseCase {
	return &SearchTasksUseCase{repository: repository}
}

type SearchTasksInput struct {
	Name   *string
	Status *string
}

func (u *SearchTasksUseCase) SearchTasks(ctx context.Context, input SearchTasksInput) ([]task.Task, error) {
	var filter task.SearchFilter

	if input.Name != nil {
		name, err := task.ParseName(*input.Name)
		if err != nil {
			return nil, err
		}
		filter.Name = &name
	}
	if input.Status != nil {
		status, err := task.ParseStatus(*input.Status)
		if err != nil {
			return nil, err
		}
		filter.Status = &status
	}

	tasks, err := u.repository.Search(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("searching tasks: %w", err)
	}

	return tasks, nil
}
