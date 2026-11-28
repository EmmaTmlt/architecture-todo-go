package task

import (
	"context"
	"errors"
	"testing"

	"uuid"

	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/memory"
	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/task"
)

func TestUpdateTask(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name     string
		input    func(id uuid.UUID) UpdateTaskInput
		wantErr  error
		wantTask task.Task
	}{
		{
			name: "should update the status only",
			input: func(id uuid.UUID) UpdateTaskInput {
				return UpdateTaskInput{ID: id, Status: new("done")}
			},
			wantTask: task.Task{Name: "Task 1", Description: "a description", Status: task.StatusDone},
		},
		{
			name: "should update the name only",
			input: func(id uuid.UUID) UpdateTaskInput {
				return UpdateTaskInput{ID: id, Name: new("Task 2")}
			},
			wantTask: task.Task{Name: "Task 2", Description: "a description", Status: task.StatusTodo},
		},
		{
			name: "should update the description only",
			input: func(id uuid.UUID) UpdateTaskInput {
				return UpdateTaskInput{ID: id, Description: new("new description")}
			},
			wantTask: task.Task{Name: "Task 1", Description: "new description", Status: task.StatusTodo},
		},
		{
			name: "should update every field",
			input: func(id uuid.UUID) UpdateTaskInput {
				return UpdateTaskInput{
					ID:          id,
					Name:        new("Task 2"),
					Description: new("new description"),
					Status:      new("in_progress"),
				}
			},
			wantTask: task.Task{Name: "Task 2", Description: "new description", Status: task.StatusInProgress},
		},
		{
			name: "should not update a task that does not exist",
			input: func(uuid.UUID) UpdateTaskInput {
				return UpdateTaskInput{ID: uuid.New(), Status: new("done")}
			},
			wantErr: task.ErrNotFound,
		},
		{
			name: "should not update with an invalid status",
			input: func(id uuid.UUID) UpdateTaskInput {
				return UpdateTaskInput{ID: id, Status: new("unknown")}
			},
			wantErr: task.ErrInvalidStatus,
		},
		{
			name: "should not update with an empty name",
			input: func(id uuid.UUID) UpdateTaskInput {
				return UpdateTaskInput{ID: id, Name: new("")}
			},
			wantErr: task.ErrInvalidName,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTaskRepository()
			original, err := task.NewTask(uuid.New(), "Task 1", "a description")
			if err != nil {
				t.Fatalf("setup: task.New() error = %v", err)
			}
			if _, err := repo.Create(ctx, original); err != nil {
				t.Fatalf("setup: Create() error = %v", err)
			}
			useCase := NewUpdateTaskUseCase(repo)

			updated, err := useCase.UpdateTask(ctx, tt.input(original.ID))

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateTask() error = %v, want %v", err, tt.wantErr)
			}

			got, findErr := repo.FindByID(ctx, original.ID)
			if findErr != nil {
				t.Fatalf("FindByID() error = %v", findErr)
			}

			if tt.wantErr != nil {
				if got != original {
					t.Errorf("task was modified despite the error: %+v", got)
				}
				return
			}

			if got != updated {
				t.Errorf("stored task %+v differs from returned task %+v", got, updated)
			}
			if got.Name != tt.wantTask.Name || got.Description != tt.wantTask.Description || got.Status != tt.wantTask.Status {
				t.Errorf("task = %+v, want name=%q description=%q status=%q",
					got, tt.wantTask.Name, tt.wantTask.Description, tt.wantTask.Status)
			}
			if got.UserID != original.UserID {
				t.Errorf("UserID changed: %v, want %v", got.UserID, original.UserID)
			}
			if got.UpdatedAt.Before(got.CreatedAt) {
				t.Errorf("UpdatedAt %v is before CreatedAt %v", got.UpdatedAt, got.CreatedAt)
			}
		})
	}
}
