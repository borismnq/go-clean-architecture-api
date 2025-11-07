package endpoints

import (
	"github.com/example/clean-architecture-demo/src/bp"
	"github.com/example/clean-architecture-demo/src/data"
	"context"
	"log"
	"net/http"
)

// App represents the application
type App struct {
	userRepo *data.InMemoryUserRepository
}

// Run starts the HTTP server
func (app *App) Run() error {
	log.Println("Initializing application...")
	
	// Initialize in-memory repository
	app.userRepo = data.NewInMemoryUserRepository()
	
	// Map HTTP handlers
	ctx := context.Background()
	app.mapHandlers(ctx)

	log.Println("Server starting on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Server failed to start:", err)
		return err
	}

	return nil
}

// mapHandlers configures all HTTP routes
func (app *App) mapHandlers(ctx context.Context) {
	// User endpoints
	http.HandleFunc("/api/v1/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			CreateUserHandler(ctx, w, r, app.userRepo)
		case http.MethodGet:
			ListUsersHandler(ctx, w, r, app.userRepo)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("GET /api/v1/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("id")
		GetUserHandler(ctx, w, r, app.userRepo, userID)
	})

	http.HandleFunc("PUT /api/v1/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("id")
		UpdateUserHandler(ctx, w, r, app.userRepo, userID)
	})

	http.HandleFunc("DELETE /api/v1/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		userID := r.PathValue("id")
		DeleteUserHandler(ctx, w, r, app.userRepo, userID)
	})

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})
}

// getUserUseCase creates a GetUserByIDUseCase instance
func getUserUseCase(repo *data.InMemoryUserRepository) *bp.GetUserByIDUseCase {
	return &bp.GetUserByIDUseCase{
		UserRepository: repo,
	}
}

// createUserUseCase creates a CreateUserUseCase instance
func createUserUseCase(repo *data.InMemoryUserRepository) *bp.CreateUserUseCase {
	return &bp.CreateUserUseCase{
		UserRepository: repo,
	}
}

// updateUserUseCase creates an UpdateUserUseCase instance
func updateUserUseCase(repo *data.InMemoryUserRepository) *bp.UpdateUserUseCase {
	return &bp.UpdateUserUseCase{
		UserRepository: repo,
	}
}
