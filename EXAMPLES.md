# API Usage Examples

This file contains example curl commands to test the API endpoints.

## Health Check

```bash
curl http://localhost:8080/health
```

## Create a User

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "id": "user001",
    "name": "Alice Johnson",
    "email": "alice@example.com"
  }'
```

## Get a User by ID

```bash
curl http://localhost:8080/api/v1/users/user001
```

## Update a User

```bash
curl -X PUT http://localhost:8080/api/v1/users/user001 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice Smith",
    "email": "alice.smith@example.com"
  }'
```

## List Users

```bash
# List all users
curl http://localhost:8080/api/v1/users

# List with pagination
curl "http://localhost:8080/api/v1/users?limit=5&offset=0"
```

## Delete a User

```bash
curl -X DELETE http://localhost:8080/api/v1/users/user001
```

## Full Test Sequence

Here's a complete sequence to test all endpoints:

```bash
# 1. Check health
curl http://localhost:8080/health

# 2. Create multiple users
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"id": "user001", "name": "Alice Johnson", "email": "alice@example.com"}'

curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"id": "user002", "name": "Bob Smith", "email": "bob@example.com"}'

curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"id": "user003", "name": "Charlie Brown", "email": "charlie@example.com"}'

# 3. List all users
curl http://localhost:8080/api/v1/users

# 4. Get specific user
curl http://localhost:8080/api/v1/users/user002

# 5. Update user
curl -X PUT http://localhost:8080/api/v1/users/user002 \
  -H "Content-Type: application/json" \
  -d '{"name": "Robert Smith"}'

# 6. Verify update
curl http://localhost:8080/api/v1/users/user002

# 7. Delete user
curl -X DELETE http://localhost:8080/api/v1/users/user003

# 8. Verify deletion
curl http://localhost:8080/api/v1/users
```

## Using HTTPie (Alternative)

If you have [HTTPie](https://httpie.io/) installed, you can use these cleaner commands:

```bash
# Create user
http POST localhost:8080/api/v1/users id=user001 name="Alice Johnson" email=alice@example.com

# Get user
http GET localhost:8080/api/v1/users/user001

# Update user
http PUT localhost:8080/api/v1/users/user001 name="Alice Smith"

# Delete user
http DELETE localhost:8080/api/v1/users/user001

# List users
http GET localhost:8080/api/v1/users
```
