package user

import (
	"errors"
	"time"

	"uuid"
)

var ErrNotFound = errors.New("user not found")
var ErrUsernameTaken = errors.New("username already taken")

type User struct {
	ID             uuid.UUID
	Username       Username
	HashedPassword HashedPassword
	AvatarKey      *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewUser(username Username, hashedPassword HashedPassword) User {
	now := time.Now()
	return User{
		ID:             uuid.New(),
		Username:       username,
		HashedPassword: hashedPassword,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}
