package user

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalidPassword = errors.New("invalid password")

type Password string
type HashedPassword string

func ParsePassword(password string) (Password, error) {
	if utf8.RuneCountInString(password) < 3 {
		return "", ErrInvalidPassword
	}
	return Password(password), nil
}
