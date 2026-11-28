package user

import (
	"context"
	"errors"
	"fmt"

	"uuid"

	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/user"
	"github.com/EmmaTmlt/architecture-todo-go/internal/ports"
)

var ErrInvalidAvatar = errors.New("invalid avatar")

type registerUserRepository interface {
	Create(ctx context.Context, user user.User) (user.User, error)
}

type RegisterUserUseCase struct {
	repository registerUserRepository
	hasher     ports.PasswordHasher
	storage    ports.FileStorage
}

func NewRegisterUserUseCase(
	repository registerUserRepository,
	hasher ports.PasswordHasher,
	storage ports.FileStorage,
) *RegisterUserUseCase {
	return &RegisterUserUseCase{repository: repository, hasher: hasher, storage: storage}
}

type RegisterUserInput struct {
	Username string
	Password string
	Avatar   *Avatar
}

type Avatar struct {
	Content []byte
}

// Validate checks the non business constraints of the input.
func (i RegisterUserInput) Validate() error {
	if i.Avatar != nil && len(i.Avatar.Content) == 0 {
		return ErrInvalidAvatar
	}
	return nil
}

func (u *RegisterUserUseCase) RegisterUser(ctx context.Context, input RegisterUserInput) (user.User, error) {
	if err := input.Validate(); err != nil {
		return user.User{}, err
	}

	username, err := user.ParseUsername(input.Username)
	if err != nil {
		return user.User{}, err
	}

	password, err := user.ParsePassword(input.Password)
	if err != nil {
		return user.User{}, err
	}

	hash, err := u.hasher.Hash(string(password))
	if err != nil {
		return user.User{}, fmt.Errorf("hashing password: %w", err)
	}

	newUser := user.NewUser(username, user.HashedPassword(hash))

	if input.Avatar != nil {
		key := fmt.Sprintf("avatars/%s", uuid.New())
		if err := u.storage.Save(ctx, key, input.Avatar.Content); err != nil {
			return user.User{}, fmt.Errorf("saving avatar: %w", err)
		}
		newUser.AvatarKey = &key
	}

	created, err := u.repository.Create(ctx, newUser)
	if err != nil {
		return user.User{}, fmt.Errorf("saving user: %w", err)
	}

	return created, nil
}
