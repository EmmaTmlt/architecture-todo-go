package user

import (
	"context"
	"errors"
	"testing"

	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/hasher"
	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/memory"
	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/user"
	"uuid"
)

func TestRegisterUser(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		input      RegisterUserInput
		wantErr    error
		wantAvatar bool
	}{
		{
			name:    "should create a user with username and password successfully",
			input:   RegisterUserInput{Username: "emmmaaa", Password: "zelrjkzrejanlazekd"},
			wantErr: nil,
		},
		{
			name: "should create a user with an avatar and store it",
			input: RegisterUserInput{
				Username: "emmmaaa",
				Password: "zelrjkzrejanlazekd",
				Avatar:   &Avatar{Content: []byte("image")},
			},
			wantAvatar: true,
		},
		{
			name:    "should not create a user when username is too short",
			input:   RegisterUserInput{Username: "ma", Password: "zelrjkzrejanlazekd"},
			wantErr: user.ErrInvalidUsername,
		},
		{
			name:    "should not create a user when password is too short",
			input:   RegisterUserInput{Username: "emmmaaa", Password: "r"},
			wantErr: user.ErrInvalidPassword,
		},
		{
			name: "should not create a user when the avatar is empty",
			input: RegisterUserInput{
				Username: "emmmaaa",
				Password: "zelrjkzrejanlazekd",
				Avatar:   &Avatar{},
			},
			wantErr: ErrInvalidAvatar,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := NewRegisterUserUseCase(memory.NewUserRepository(), hasher.NewBcrypt(), memory.NewFileStorage())

			created, err := useCase.RegisterUser(ctx, tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("RegisterUser() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if created.ID != (uuid.UUID{}) {
					t.Errorf("RegisterUser() id = %v, want zero UUID on error", created.ID)
				}
				return
			}
			if created.ID == (uuid.UUID{}) {
				t.Error("RegisterUser() returned a zero UUID, want a generated one")
			}
			if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
				t.Error("RegisterUser() returned a user without CreatedAt/UpdatedAt")
			}
			if (created.AvatarKey != nil) != tt.wantAvatar {
				t.Errorf("RegisterUser() avatar key = %v, want avatar: %v", created.AvatarKey, tt.wantAvatar)
			}
		})
	}
}

func TestRegisterUser_UsernameTaken(t *testing.T) {
	ctx := context.Background()
	useCase := NewRegisterUserUseCase(memory.NewUserRepository(), hasher.NewBcrypt(), memory.NewFileStorage())
	input := RegisterUserInput{Username: "emmmaaa", Password: "zelrjkzrejanlazekd"}

	if _, err := useCase.RegisterUser(ctx, input); err != nil {
		t.Fatalf("first RegisterUser() error = %v", err)
	}

	_, err := useCase.RegisterUser(ctx, input)
	if !errors.Is(err, user.ErrUsernameTaken) {
		t.Fatalf("second RegisterUser() error = %v, want %v", err, user.ErrUsernameTaken)
	}
}
