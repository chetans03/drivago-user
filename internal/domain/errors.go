package domain

import (
	"errors"
	"fmt"
)

var ErrRoleNotFound = errors.New("role not found")

type DuplicateFieldError struct {
	Field string
}

func (e *DuplicateFieldError) Error() string {
	if e.Field == "" {
		return "registration conflicts with an existing record"
	}
	return fmt.Sprintf("%s is already registered", e.Field)
}
