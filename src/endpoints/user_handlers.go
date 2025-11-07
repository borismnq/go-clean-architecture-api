package endpoints

import (
	"github.com/example/clean-architecture-demo/src/bp"
	"github.com/example/clean-architecture-demo/src/data"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// CreateUserRequest represents the request body for creating a user
type CreateUserRequest struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CreateUserResponse represents the response for creating a user
type CreateUserResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

// UpdateUserRequest represents the request body for updating a user
type UpdateUserRequest struct {
	Name  *string `json:"name,omitempty"`
	Email *string `json:"email,omitempty"`
}

// CreateUserHandler handles POST /api/v1/users
func CreateUserHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, repo *data.InMemoryUserRepository) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	useCase := &bp.CreateUserUseCase{UserRepository: repo}
	params := &bp.CreateUserUseCaseParams{
		ID:    req.ID,
		Name:  req.Name,
		Email: req.Email,
	}

	response, err := useCase.Run(params)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(CreateUserResponse{
		ID:      response.User.ID,
		Name:    response.User.Name,
		Email:   response.User.Email,
		Message: "User created successfully",
	})
}

// GetUserHandler handles GET /api/v1/users/{id}
func GetUserHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, repo *data.InMemoryUserRepository, userID string) {
	useCase := &bp.GetUserByIDUseCase{UserRepository: repo}
	params := &bp.GetUserByIDUseCaseParams{ID: userID}

	response, err := useCase.Run(params)
	if err != nil {
		log.Printf("Error getting user: %v", err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response.User)
}

// UpdateUserHandler handles PUT /api/v1/users/{id}
func UpdateUserHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, repo *data.InMemoryUserRepository, userID string) {
	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	useCase := &bp.UpdateUserUseCase{UserRepository: repo}
	params := &bp.UpdateUserUseCaseParams{
		ID:    userID,
		Name:  req.Name,
		Email: req.Email,
	}

	response, err := useCase.Run(params)
	if err != nil {
		log.Printf("Error updating user: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response.User)
}

// DeleteUserHandler handles DELETE /api/v1/users/{id}
func DeleteUserHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, repo *data.InMemoryUserRepository, userID string) {
	err := repo.DeleteUser(userID)
	if err != nil {
		log.Printf("Error deleting user: %v", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User deleted successfully",
	})
}

// ListUsersHandler handles GET /api/v1/users
func ListUsersHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, repo *data.InMemoryUserRepository) {
	// Parse pagination parameters
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10 // default
	offset := 0 // default

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = o
		}
	}

	users, err := repo.ListUsers(limit, offset)
	if err != nil {
		log.Printf("Error listing users: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"users":  users,
		"limit":  limit,
		"offset": offset,
		"count":  len(users),
	})
}
