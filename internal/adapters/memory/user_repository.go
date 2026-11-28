package memory

import (
	"context"
	"sync"

	"github.com/EmmaTmlt/architecture-todo-go/internal/domain/user"
)

type UserRepository struct {
	mu    sync.RWMutex
	users map[string]user.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{users: make(map[string]user.User)}
}

func (r *UserRepository) Create(ctx context.Context, u user.User) (user.User, error) {
	err := ctx.Err()
	if err != nil {
		return user.User{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	key := string(u.Username)
	_, exists := r.users[key]
	if exists {
		return user.User{}, user.ErrUsernameTaken
	}

	r.users[key] = u
	return u, nil
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (user.User, error) {
	err := ctx.Err()
	if err != nil {
		return user.User{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	u, ok := r.users[username]
	if !ok {
		return user.User{}, user.ErrNotFound
	}
	return u, nil
}
