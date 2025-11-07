package data

import (
	"github.com/example/clean-architecture-demo/src/bp/domain"
	"fmt"
	"sync"
)

// InMemoryUserRepository is a simple in-memory implementation for demonstration
// In a real application, this would connect to a database
type InMemoryUserRepository struct {
	users map[string]domain.User
	mu    sync.RWMutex
}

// NewInMemoryUserRepository creates a new in-memory user repository
func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: make(map[string]domain.User),
	}
}

// GetUserById retrieves a user by ID
func (repo *InMemoryUserRepository) GetUserById(userId string) (*domain.User, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	user, exists := repo.users[userId]
	if !exists {
		return nil, fmt.Errorf("user not found: %s", userId)
	}

	return &user, nil
}

// UpdateUser updates one or more users
func (repo *InMemoryUserRepository) UpdateUser(users []domain.User) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	for _, user := range users {
		if _, exists := repo.users[user.ID]; !exists {
			return fmt.Errorf("user not found: %s", user.ID)
		}
		repo.users[user.ID] = user
	}

	return nil
}

// AddUser adds a new user
func (repo *InMemoryUserRepository) AddUser(user domain.User) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	if _, exists := repo.users[user.ID]; exists {
		return fmt.Errorf("user already exists: %s", user.ID)
	}

	repo.users[user.ID] = user
	return nil
}

// DeleteUser deletes a user by ID
func (repo *InMemoryUserRepository) DeleteUser(userId string) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	if _, exists := repo.users[userId]; !exists {
		return fmt.Errorf("user not found: %s", userId)
	}

	delete(repo.users, userId)
	return nil
}

// ListUsers retrieves a paginated list of users
func (repo *InMemoryUserRepository) ListUsers(limit int, offset int) ([]domain.User, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	users := make([]domain.User, 0, len(repo.users))
	for _, user := range repo.users {
		users = append(users, user)
	}

	// Simple pagination
	start := offset
	if start >= len(users) {
		return []domain.User{}, nil
	}

	end := start + limit
	if end > len(users) {
		end = len(users)
	}

	return users[start:end], nil
}
