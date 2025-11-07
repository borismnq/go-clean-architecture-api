package bp

import (
	"github.com/example/clean-architecture-demo/src/bp/domain"
	"github.com/example/clean-architecture-demo/src/bp/repository"
	"log"
)

// GetUserByIDUseCaseParams contains the parameters for getting a user by ID
type GetUserByIDUseCaseParams struct {
	ID string
}

// GetUserByIDUseCaseResponse contains the response after getting a user
type GetUserByIDUseCaseResponse struct {
	User domain.User
}

// GetUserByIDUseCase handles the business logic for retrieving users by ID
type GetUserByIDUseCase struct {
	UserRepository repository.UserRepository
}

// Run executes the get user by ID use case
func (uc *GetUserByIDUseCase) Run(params *GetUserByIDUseCaseParams) (*GetUserByIDUseCaseResponse, error) {
	log.Printf("Getting user by ID: %s", params.ID)

	user, err := uc.UserRepository.GetUserById(params.ID)
	if err != nil {
		return nil, err
	}

	return &GetUserByIDUseCaseResponse{User: *user}, nil
}
