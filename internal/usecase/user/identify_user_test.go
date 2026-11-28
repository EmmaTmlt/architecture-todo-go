package user

import (
	"context"
	"errors"
	"testing"

	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/hasher"
	"github.com/EmmaTmlt/architecture-todo-go/internal/adapters/memory"
	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/user"
	"github.com/EmmaTmlt/architecture-todo-go/internal/ports"
)

func TestIdentifyUser(t *testing.T) {
	ctx := context.Background()

	userRepo := memory.NewUserRepository()
	passwordHasher := hasher.NewBcrypt()
	registerUseCase := NewRegisterUserUseCase(userRepo, passwordHasher, memory.NewFileStorage())
	_, err := registerUseCase.RegisterUser(ctx, RegisterUserInput{
		Username: "emmmaaa",
		Password: "zelrjkzrejanlazekd",
	})
	if err != nil {
		t.Fatalf("setup: RegisterUser() error = %v", err)
	}

	tests := []struct {
		name    string
		input   IdentifyUserInput
		want    bool
		wantErr error
	}{
		{
			name:  "should identify a user with username and password successfully",
			input: IdentifyUserInput{Username: "emmmaaa", Password: "zelrjkzrejanlazekd"},
			want:  true,
		},
		{
			name:    "should not identify an unknown user",
			input:   IdentifyUserInput{Username: "unknown", Password: "zelrjkzrejanlazekd"},
			wantErr: user.ErrNotFound,
		},
		{
			name:    "should not identify a user with a wrong password",
			input:   IdentifyUserInput{Username: "emmmaaa", Password: "wrong-password"},
			wantErr: ports.ErrPasswordMismatch,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useCase := NewIdentifyUserUseCase(userRepo, passwordHasher)

			ok, err := useCase.IdentifyUser(ctx, tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("IdentifyUser() error = %v, want %v", err, tt.wantErr)
			}
			if ok != tt.want {
				t.Errorf("IdentifyUser() ok = %v, want %v", ok, tt.want)
			}
		})
	}
}
