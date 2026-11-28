package task

import (
	"context"
	"errors"
	"testing"

	"uuid"

	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/memory"
	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/task"
)

func TestCreateTask(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	tests := []struct {
		name    string
		input   CreateTaskInput
		wantErr error
	}{
		{
			name:  "should create a task successfully",
			input: CreateTaskInput{UserID: userID, Name: "Task 1", Description: "descriptionnnnnnn"},
		},
		{
			name:    "should not create a task without a name",
			input:   CreateTaskInput{UserID: userID, Name: "", Description: "descriptionnnnnnn"},
			wantErr: task.ErrInvalidName,
		},
		{
			name:    "should not create a task without a description",
			input:   CreateTaskInput{UserID: userID, Name: "Task 1", Description: ""},
			wantErr: task.ErrInvalidDescription,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTaskRepository()
			useCase := NewCreateTaskUseCase(repo)

			created, err := useCase.CreateTask(ctx, tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreateTask() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			saved, err := repo.FindByID(ctx, created.ID)
			if err != nil {
				t.Fatalf("task was not saved: %v", err)
			}
			if saved.Name != task.Name(tt.input.Name) || saved.Status != task.StatusTodo {
				t.Errorf("saved task = %+v, want name %q and status %q", saved, tt.input.Name, task.StatusTodo)
			}
		})
	}
}
