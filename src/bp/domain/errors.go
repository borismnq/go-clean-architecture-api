package domain

import "fmt"

type UserNotFoundError struct {
	Message string
}

func (e *UserNotFoundError) Error() string {
	return fmt.Sprintf("Error -> %s", e.Message)
}
