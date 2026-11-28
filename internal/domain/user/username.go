package user

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalidUsername = errors.New("invalid username")

type Username string

func ParseUsername(username string) (Username, error) {
	if utf8.RuneCountInString(username) < 3 {
		return "", ErrInvalidUsername
	}
	return Username(username), nil
}
