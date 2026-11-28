package task

import "errors"

var ErrInvalidName = errors.New("invalid name")

type Name string

func ParseName(name string) (Name, error) {
	if name == "" {
		return "", ErrInvalidName
	}
	return Name(name), nil
}
