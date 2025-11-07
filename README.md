# Go Clean Architecture Demo

A demonstration project showcasing **Clean Architecture** principles in Go, implementing a simple RESTful API for user management.

## 🎯 Purpose

This project demonstrates:
- **Clean Architecture** (Hexagonal Architecture) pattern
- **Domain-Driven Design** principles
- **Repository Pattern** for data abstraction
- **Use Case** pattern for business logic
- **RESTful API** design
- **In-memory data storage** (easily replaceable with any database)

## 🏗️ Architecture

The project follows Clean Architecture with clear separation of concerns:

```
src/
├── bp/                    # Business Logic Layer
│   ├── domain/           # Domain models and entities
│   ├── repository/       # Repository interfaces
│   ├── *_use_case.go    # Use cases (business logic)
├── data/                 # Data Layer
│   └── *_repository_*.go # Repository implementations
├── endpoints/            # Presentation Layer
│   ├── app.go           # Application setup
│   └── *_handlers.go    # HTTP handlers
└── main.go              # Application entry point
```

### Layers:

1. **Domain Layer** (`bp/domain/`): Core business entities and rules
2. **Use Case Layer** (`bp/`): Application-specific business logic
3. **Repository Layer** (`bp/repository/`, `data/`): Data access abstraction
4. **Presentation Layer** (`endpoints/`): HTTP handlers and routing

## 🚀 Getting Started

### Prerequisites
- Go 1.23.2 or higher

### Installation

1. Clone the repository
2. Install dependencies:
```bash
go mod tidy
```

### Running the Application

```bash
go run src/main.go
```

The server will start on `http://localhost:8080`

### Building

```bash
go build -C src/ -o ../app
./app
```

## 📡 API Endpoints

### Health Check
```bash
GET /health
```

### User Management

#### Create User
```bash
POST /api/v1/users
Content-Type: application/json

{
  "id": "user123",
  "name": "John Doe",
  "email": "john@example.com"
}
```

#### Get User
```bash
GET /api/v1/users/{id}
```

#### Update User
```bash
PUT /api/v1/users/{id}
Content-Type: application/json

{
  "name": "Jane Doe",
  "email": "jane@example.com"
}
```

#### Delete User
```bash
DELETE /api/v1/users/{id}
```

#### List Users
```bash
GET /api/v1/users?limit=10&offset=0
```

## 🧪 Testing

Run tests with:
```bash
go test ./...
```

## 🛠️ Technologies

- **Go 1.23.2**: Programming language
- **net/http**: HTTP server (standard library)
- **encoding/json**: JSON handling (standard library)

## 📚 Key Concepts Demonstrated

### Clean Architecture Benefits
- **Independence**: Business logic is independent of frameworks, UI, and databases
- **Testability**: Business rules can be tested without external dependencies
- **Flexibility**: Easy to swap implementations (e.g., change from in-memory to PostgreSQL)
- **Maintainability**: Clear separation of concerns makes code easier to understand and modify

### Design Patterns
- **Repository Pattern**: Abstracts data access logic
- **Use Case Pattern**: Encapsulates business logic
- **Dependency Injection**: Loose coupling between layers
- **Builder Pattern**: Demonstrated in domain layer

## 🔄 Extending the Project

This project uses an in-memory repository for simplicity. To add a real database:

1. Implement the `UserRepository` interface in `src/data/`
2. Update the dependency injection in `src/endpoints/app.go`
3. No changes needed in business logic or handlers!

Example databases you could integrate:
- PostgreSQL with `pgx`
- MongoDB with `mongo-go-driver`
- Redis with `go-redis`
- Firestore with `cloud.google.com/go/firestore`

## 📝 License

This is a demonstration project for educational purposes.
