package user

import (
	"context"
	"fmt"

	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/user"
	"github.com/EmmaTmlt/architecture-todo-go/internal/ports"
)

type identifyUserRepository interface {
	FindByUsername(ctx context.Context, username string) (user.User, error)
}

type IdentifyUserUseCase struct {
	repository identifyUserRepository
	hasher     ports.PasswordHasher
}

func NewIdentifyUserUseCase(repository identifyUserRepository, hasher ports.PasswordHasher) *IdentifyUserUseCase {
	return &IdentifyUserUseCase{repository: repository, hasher: hasher}
}

type IdentifyUserInput struct {
	Username string
	Password string
}

func (u *IdentifyUserUseCase) IdentifyUser(ctx context.Context, input IdentifyUserInput) (bool, error) {
	found, err := u.repository.FindByUsername(ctx, input.Username)
	if err != nil {
		return false, fmt.Errorf("finding user: %w", err)
	}

	if err := u.hasher.Compare(string(found.HashedPassword), input.Password); err != nil {
		return false, fmt.Errorf("comparing password: %w", err)
	}

	return true, nil
}
