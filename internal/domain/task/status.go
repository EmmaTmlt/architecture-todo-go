package task

import "errors"

var ErrInvalidStatus = errors.New("invalid status")

type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

func ParseStatus(status string) (Status, error) {
	s := Status(status)
	switch s {
	case StatusTodo, StatusInProgress, StatusDone:
		return s, nil
	default:
		return "", ErrInvalidStatus
	}
}
