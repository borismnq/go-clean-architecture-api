package bp

import (
	"github.com/example/clean-architecture-demo/src/bp/domain"
	"github.com/example/clean-architecture-demo/src/bp/repository"
	"log"
	"time"
)

// CreateUserUseCaseParams contains the parameters for creating a user
type CreateUserUseCaseParams struct {
	ID    string
	Name  string
	Email string
}

// CreateUserUseCaseResponse contains the response after creating a user
type CreateUserUseCaseResponse struct {
	User domain.User
}

// CreateUserUseCase handles the business logic for creating users
type CreateUserUseCase struct {
	UserRepository repository.UserRepository
}

// Run executes the create user use case
func (uc *CreateUserUseCase) Run(params *CreateUserUseCaseParams) (*CreateUserUseCaseResponse, error) {
	log.Printf("Creating user: %s, %s", params.ID, params.Email)

	now := time.Now()
	user := domain.User{
		ID:        params.ID,
		Name:      params.Name,
		Email:     params.Email,
		CreatedAt: now,
		UpdatedAt: now,
		IsActive:  true,
		Metadata:  make(map[string]interface{}),
	}

	err := uc.UserRepository.AddUser(user)
	if err != nil {
		return nil, err
	}

	return &CreateUserUseCaseResponse{User: user}, nil
}
