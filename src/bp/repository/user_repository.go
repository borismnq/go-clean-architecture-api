package repository

import (
	"github.com/example/clean-architecture-demo/src/bp/domain"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	GetUserById(userId string) (*domain.User, error)
	UpdateUser(users []domain.User) error
	AddUser(user domain.User) error
	DeleteUser(userId string) error
	ListUsers(limit int, offset int) ([]domain.User, error)
}
