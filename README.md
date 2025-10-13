# Go Web Server

A minimal REST API server built with Go, Gin, and SQLite for user management and authentication.

## 🎯 Learning Objectives

This project demonstrates:
- Go web service development with Gin framework
- Secure password storage using bcrypt
- UUID-based resource identification
- REST API design and implementation
- Input validation and error handling
- Integration testing
- SQLite database integration

## 🏗️ Project Structure

```bash
go-server/
├── main.go
├── user/
│   ├── controller.go
│   ├── data.go
│   ├── service.go
│   └── type.go
├── go.mod
└── go.sum
```
## 🚀 Getting Started

### Prerequisites
- Go 1.19 or higher
- SQLite (embedded)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd go-server
```
2. Install dependencies:
```bash
go mod tidy
```

3. Set up environment variables(optional):
```bash
export PORT=8080
export DATABASE_URL="file:app.db?_foreign_keys=on"
export BCRYPT_COST=12
```

4. Run the server:
```bash
go run ./cmd/server
```

The server will start on `http://localhost:8080`

## 📚 API Documentation

### User Management

#### Create User
```http
POST /users
Content-Type: application/json

{
  "name": "Alice",
  "email": "alice@example.com",
  "password": "secret123"
}
```

**Response (201 Created):**
```json
{
  "id": "f9b6b2ad-9c8e-4c38-8659-c0da1a0f9f1b",
  "name": "Alice",
  "email": "alice@example.com",
  "createdAt": "2025-10-13T15:04:05Z",
  "updatedAt": "2025-10-13T15:04:05Z"
}
```

#### List Users
```http
GET /users?limit=20&offset=0
```

**Response (200 OK):**
```json
[
  {
    "id": "f9b6b2ad-9c8e-4c38-8659-c0da1a0f9f1b",
    "name": "Alice",
    "email": "alice@example.com",
    "createdAt": "2025-10-13T15:04:05Z",
    "updatedAt": "2025-10-13T15:04:05Z"
  }
]
```

#### Get User by ID
```http
GET /users/{id}
```

#### Delete User
```http
DELETE /users/{id}
```

**Response:** `204 No Content` on success, `404 Not Found` if user doesn't exist

### Authentication

#### Login
```http
POST /auth/login
Content-Type: application/json

{
  "email": "alice@example.com",
  "password": "secret123"
}
```

**Response (200 OK):**
```json
{
  "token": "opaque-or-jwt-token",
  "userId": "f9b6b2ad-9c8e-4c38-8659-c0da1a0f9f1b"
}
```

## 🔒 Security Features

- **Password Security**: All passwords are hashed using bcrypt with cost factor 12
- **UUID Identifiers**: All user IDs are UUIDv4 for security and uniqueness
- **Input Validation**: Email format validation and password policy (minimum 8 characters)
- **Error Handling**: Consistent error responses with appropriate HTTP status codes

## 📋 Error Responses

All errors return JSON in the following format:
```json
{
  "error": "Error message description"
}
```

### HTTP Status Codes
- `400 Bad Request` - Invalid input or validation errors
- `401 Unauthorized` - Invalid credentials
- `404 Not Found` - Resource not found
- `409 Conflict` - Duplicate email address
- `500 Internal Server Error` - Unexpected server errors

## 🗄️ Database Schema

```sql
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,             -- UUID
  name TEXT NOT NULL,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);
```

## 🧪 Testing

Run all tests:
```bash
go test ./...
```

Run tests with verbose output:
```bash
go test -v ./...
```

## 📝 Example Usage

### Using cURL

Create a new user:
```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com","password":"secret123"}'
```

List all users:
```bash
curl http://localhost:8080/users
```

Get specific user:
```bash
curl http://localhost:8080/users/<uuid>
```

Delete user:
```bash
curl -X DELETE http://localhost:8080/users/<uuid> -i
```

Login:
```bash
curl -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"secret123"}'
```

## 🛠️ Development

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `DATABASE_URL` | `file:app.db?_foreign_keys=on` | SQLite database path |
| `BCRYPT_COST` | `12` | Bcrypt hashing cost |

### Code Organization

- `internal/user/` - User domain logic (models, store, service)
- `internal/http/` - HTTP layer (routes, handlers, middleware)  
- `internal/db/` - Database connection and migrations
- `cmd/server/` - Application entry point

## ✅ Acceptance Criteria

- [ ] POST /users creates a user with UUID and bcrypt hash
- [ ] GET /users returns paginated list (no password fields)
- [ ] GET /users/:id returns one user by UUID
- [ ] DELETE /users/:id deletes by UUID (idempotent 204/404)
- [ ] POST /auth/login validates credentials and returns a token
- [ ] Input validation with meaningful 400 errors
- [ ] Proper status codes for all error cases (401/404/409/...)
- [ ] Clean project structure and idiomatic Go
- [ ] Minimal tests run and pass (go test ./...)
- [ ] README documents endpoints, how to run, and example requests

## 📄 Assignment Requirements

This is a homework assignment to build a minimal Go web server with the following requirements:

### Required Features
1. **User Resource (CRUD subset)** - Create, Read, List, Delete operations
2. **Authentication** - Login endpoint with bcrypt password verification
3. **Security** - UUID identifiers, bcrypt password hashing, input validation
4. **Persistence** - SQLite database with proper schema
5. **Testing** - Integration tests for handlers
6. **Documentation** - This README with API documentation

### Technical Stack
- **Framework**: Gin web framework
- **Database**: SQLite with database/sql or GORM
- **Security**: bcrypt for password hashing, UUIDv4 for identifiers
- **Testing**: Go's built-in testing package

### Validation Rules
- Email must be unique and properly formatted
- Password minimum 8 characters
- All required fields must be present
- Proper HTTP status codes for all scenarios
