package bp

import (
	"github.com/example/clean-architecture-demo/src/bp/domain"
	"github.com/example/clean-architecture-demo/src/bp/repository"
	"log"
	"time"
)

// UpdateUserUseCaseParams contains the parameters for updating a user
type UpdateUserUseCaseParams struct {
	ID    string
	Name  *string
	Email *string
}

// UpdateUserUseCaseResponse contains the response after updating a user
type UpdateUserUseCaseResponse struct {
	User domain.User
}

// UpdateUserUseCase handles the business logic for updating users
type UpdateUserUseCase struct {
	UserRepository repository.UserRepository
}

// Run executes the update user use case
func (uc *UpdateUserUseCase) Run(params *UpdateUserUseCaseParams) (*UpdateUserUseCaseResponse, error) {
	log.Printf("Updating user: %s", params.ID)

	user, err := uc.UserRepository.GetUserById(params.ID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if params.Name != nil {
		user.Name = *params.Name
	}
	if params.Email != nil {
		user.Email = *params.Email
	}

	user.UpdatedAt = time.Now()

	err = uc.UserRepository.UpdateUser([]domain.User{*user})
	if err != nil {
		return nil, err
	}

	return &UpdateUserUseCaseResponse{User: *user}, nil
}
