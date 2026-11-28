package task

import (
	"context"
	"errors"
	"testing"

	"uuid"

	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/memory"
	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/task"
)

func TestSearchTasks(t *testing.T) {
	ctx := context.Background()

	repo := memory.NewTaskRepository()
	userID := uuid.New()
	seed := []struct {
		name   string
		status task.Status
	}{
		{"Task 1", task.StatusTodo},
		{"Task 2", task.StatusTodo},
		{"Task 3", task.StatusDone},
		{"Task 3", task.StatusInProgress},
	}
	for _, s := range seed {
		newTask, err := task.NewTask(userID, s.name, "a description")
		if err != nil {
			t.Fatalf("setup: task.New() error = %v", err)
		}
		newTask.Status = s.status

		if _, err := repo.Create(ctx, newTask); err != nil {
			t.Fatalf("setup: Create() error = %v", err)
		}
	}

	tests := []struct {
		name      string
		input     SearchTasksInput
		wantCount int
		wantErr   error
	}{
		{
			name:      "should return every task without filter",
			input:     SearchTasksInput{},
			wantCount: 4,
		},
		{
			name:      "should filter by status",
			input:     SearchTasksInput{Status: new("todo")},
			wantCount: 2,
		},
		{
			name:      "should filter by name",
			input:     SearchTasksInput{Name: new("Task 1")},
			wantCount: 1,
		},
		{
			name:      "should return every task sharing a name",
			input:     SearchTasksInput{Name: new("Task 3")},
			wantCount: 2,
		},
		{
			name:      "should return an empty list when no task matches the name",
			input:     SearchTasksInput{Name: new("unknown")},
			wantCount: 0,
		},
		{
			name:    "should not filter with an invalid status",
			input:   SearchTasksInput{Status: new("unknown")},
			wantErr: task.ErrInvalidStatus,
		},
		{
			name:    "should not filter with an empty name",
			input:   SearchTasksInput{Name: new("")},
			wantErr: task.ErrInvalidName,
		},
		{
			name:      "should combine the name and the status filters",
			input:     SearchTasksInput{Name: new("Task 3"), Status: new("done")},
			wantCount: 1,
		},
		{
			name:      "should return nothing when the combined filters do not match",
			input:     SearchTasksInput{Name: new("Task 1"), Status: new("done")},
			wantCount: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := NewSearchTasksUseCase(repo)

			tasks, err := useCase.SearchTasks(ctx, tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("SearchTasks() error = %v, want %v", err, tt.wantErr)
			}
			if len(tasks) != tt.wantCount {
				t.Errorf("SearchTasks() returned %d tasks, want %d", len(tasks), tt.wantCount)
			}
		})
	}
}
