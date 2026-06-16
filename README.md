# User API

A RESTful API built with Go to manage users with **name** and **date of birth** (DOB). The API dynamically calculates and returns a user's age when fetching user details.

## Tech Stack

- **Framework**: [GoFiber](https://gofiber.io/)
- **Database**: PostgreSQL
- **Query Generation**: [SQLC](https://sqlc.dev/)
- **Logging**: [Uber Zap](https://github.com/uber-go/zap)
- **Validation**: [go-playground/validator](https://github.com/go-playground/validator)
- **Containerization**: Docker & Docker Compose

## Project Structure

```
user-api/
├── cmd/
│   ├── server/main.go          # Application entry point
│   └── migrate/main.go         # SQL migration utility
├── config/config.go            # Environment configuration
├── db/
│   ├── migrations/             # SQL migration files
│   ├── queries/                # SQLC query definitions
│   └── sqlc/                   # SQLC generated Go code
├── internal/
│   ├── handler/                # HTTP request handlers
│   ├── logger/                 # Uber Zap logger setup
│   ├── middleware/             # Request ID & request logger
│   ├── models/                 # DTOs and age calculation
│   ├── repository/             # Data access layer
│   ├── routes/                 # Route registration
│   └── service/                # Business logic layer
├── Dockerfile
├── docker-compose.yml
└── .env                        # Environment variables
```

## Prerequisites

- Go 1.22+
- PostgreSQL 14+
- Docker & Docker Compose (optional, for containerized setup)

## Quick Start

### Option 1: Docker Compose (Recommended)

```bash
# Start PostgreSQL and the API in containers
docker-compose up --build

# The API will be available at http://localhost:8080
```

### Option 2: Local Development

1. **Clone the repository**
   ```bash
   git clone https://github.com/Bhanu280801/user-api.git
   cd user-api
   ```

2. **Set up PostgreSQL**
   ```bash
   # Create the database (e.g. using pgAdmin or createdb)
   createdb userdb

   # Run the migration (using the built-in Go script)
   go run ./cmd/migrate/main.go
   ```
   *(Alternatively, run `psql -U postgres -d userdb -f db/migrations/001_create_users.sql`)*

3. **Configure environment**
   ```bash
   # Edit .env with your database credentials
   APP_PORT=8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=postgres
   DB_NAME=userdb
   DB_SSLMODE=disable
   ```

4. **Install dependencies and run**
   ```bash
   go mod tidy
   go run ./cmd/server
   ```

## API Endpoints

### Create User

```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "dob": "1990-05-10"}'
```

**Response** (`201 Created`):
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID

```bash
curl http://localhost:8080/users/1
```

**Response** (`200 OK`):
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

### List All Users (with Pagination)

```bash
curl "http://localhost:8080/users?page=1&limit=10"
```

**Response** (`200 OK`):
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 36
  }
]
```

### Update User

```bash
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Updated", "dob": "1991-03-15"}'
```

**Response** (`200 OK`):
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

```bash
curl -X DELETE http://localhost:8080/users/1
```

**Response**: `204 No Content`

## Features

- **Dynamic age calculation** — age is computed from DOB using Go's `time` package, never stored
- **Input validation** — request bodies validated with `go-playground/validator`
- **Structured logging** — JSON logs via Uber Zap with request ID correlation
- **Request middleware** — automatic `X-Request-Id` header and request duration logging
- **Pagination** — `GET /users` supports `?page=` and `?limit=` query parameters
- **Docker support** — one-command setup with `docker-compose up`
- **Graceful shutdown** — handles `SIGINT`/`SIGTERM` for clean server termination

## Running Tests

```bash
go test ./internal/models/ -v
```

## License

MIT
