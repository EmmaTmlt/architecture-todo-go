package task

import (
	"errors"
	"time"

	"uuid"
)

var ErrInvalidDescription = errors.New("invalid description")
var ErrNotFound = errors.New("task not found")

type Task struct {
	ID          uuid.UUID
	Name        Name
	Description string
	Status      Status
	UserID      uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewTask(userID uuid.UUID, name, description string) (Task, error) {
	parsedName, err := ParseName(name)
	if err != nil {
		return Task{}, err
	}
	if description == "" {
		return Task{}, ErrInvalidDescription
	}

	now := time.Now()
	return Task{
		ID:          uuid.New(),
		Name:        parsedName,
		Description: description,
		Status:      StatusTodo,
		UserID:      userID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

type SearchFilter struct {
	Name   *Name
	Status *Status
}
