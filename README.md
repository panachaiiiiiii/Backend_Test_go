# Hospital Middleware API

A production-quality backend service built with Go that acts as middleware between hospital systems, providing patient search and staff management with JWT authentication.

## Features

- **JWT Authentication** - Secure token-based authentication with bcrypt password hashing
- **Clean Architecture** - Separation of concerns with dependency injection
- **PostgreSQL Database** - Persistent storage with GORM ORM
- **Patient Search** - Multi-field search with caching
- **Staff Management** - Staff creation and login
- **Docker Ready** - Complete containerization with docker-compose
- **Unit Tests** - Comprehensive test coverage

## Tech Stack

- Go 1.26+
- Gin Framework
- PostgreSQL
- GORM
- JWT Authentication
- Docker & Docker Compose
- Nginx
- Unit Testing with testify

## Project Structure

```
backendTest/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go               # Configuration management
│   ├── handler/
│   │   ├── staff_handler.go        # Staff endpoints
│   │   └── patient_handler.go      # Patient endpoints
│   ├── middleware/
│   │   └── auth.go                 # JWT authentication middleware
│   ├── model/
│   │   ├── staff.go                # Staff database model
│   │   └── patient.go              # Patient database model
│   ├── repository/
│   │   ├── database.go             # Database connection
│   │   ├── staff_repository.go     # Staff data access
│   │   └── patient_repository.go   # Patient data access
│   ├── service/
│   │   ├── auth_service.go         # Staff business logic
│   │   └── patient_service.go      # Patient business logic
│   └── auth/
│       └── jwt.go                  # JWT utilities
├── tests/
│   └── staff_service_test.go       # Unit tests
├── Dockerfile                      # Application container
├── docker-compose.yml              # Multi-container setup
├── nginx.conf                      # Nginx configuration
├── .env.example                    # Environment variables template
├── go.mod                          # Go dependencies
└── README.md                       # This file
```

## Installation

### Prerequisites

- Go 1.26+
- Docker & Docker Compose
- PostgreSQL (if running locally)

### Local Setup

1. Clone the repository:

```bash
git clone <repository-url>
cd backendTest
```

2. Install dependencies:

```bash
go mod download
```

3. Copy environment variables:

```bash
cp .env.example .env
```

4. Update `.env` with your configuration:

```env
DATABASE_URL=postgres://your_user:your_password@localhost:5432/hospital_db?sslmode=disable
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
HOSPITAL_API_URL=http://localhost:3000/api/v1
PORT=8080
```

5. Run the application:

```bash
go run cmd/server/main.go
```

### Docker Setup

1. Start all services:

```bash
docker compose up --build
```

2. The API will be available at `http://localhost:80`

## API Documentation

### Base URL

```
http://localhost/api/v1
```

### Endpoints

#### 1. Create Staff

Create a new staff account.

**Endpoint:** `POST /staff/create`

**Request Body:**

```json
{
  "username": "admin",
  "password": "123456",
  "hospital": "HospitalA"
}
```

**Response (201 Created):**

```json
{
  "id": 1,
  "username": "admin",
  "hospital": "HospitalA"
}
```

#### 2. Login Staff

Authenticate and receive a JWT token.

**Endpoint:** `POST /staff/login`

**Request Body:**

```json
{
  "username": "admin",
  "password": "123456",
  "hospital": "HospitalA"
}
```

**Response (200 OK):**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### 3. Search Patient

Search for patient information (requires authentication).

**Endpoint:** `POST /patient/search`

**Headers:**

```
Authorization: Bearer <token>
```

**Request Body:**

```json
{
  "national_id": "1234567890123",
  "passport_id": "AB1234567",
  "first_name": "John",
  "last_name": "Doe",
  "phone_number": "0812345678"
}
```

**Response (200 OK):**

```json
{
  "id": 1,
  "hospital": "HospitalA",
  "hn": "HN000001",
  "national_id": "1234567890123",
  "passport_id": "AB1234567",
  "first_name_th": "จอห์น",
  "middle_name_th": "มิชCELL",
  "last_name_th": "โดoe",
  "first_name_en": "John",
  "middle_name_en": "Michael",
  "last_name_en": "Doe",
  "dob": "1990-01-15",
  "phone": "0812345678",
  "email": "john.doe@example.com",
  "gender": "M",
  "created_at": "2026-01-01T00:00:00Z",
  "updated_at": "2026-01-01T00:00:00Z"
}
```

**Multiple Results Response:**

```json
{
    "patients": [
        {
            "id": 1,
            "hospital": "HospitalA",
            "hn": "HN000001",
            "first_name_th": "จอห์น",
            "last_name_th": "โดoe",
            ...
        },
        {
            "id": 2,
            "hospital": "HospitalA",
            "hn": "HN000002",
            "first_name_th": "จอห์น",
            "last_name_th": "สมชาย",
            ...
        }
    ]
}
```

## Environment Variables

| Variable           | Description                      | Default                                                                            |
| ------------------ | -------------------------------- | ---------------------------------------------------------------------------------- |
| `DATABASE_URL`     | PostgreSQL connection string     | `postgres://hospital_user:hospital_pass@postgres:5432/hospital_db?sslmode=disable` |
| `JWT_SECRET`       | Secret key for JWT token signing | `your-super-secret-jwt-key-change-this-in-production`                              |
| `HOSPITAL_API_URL` | Hospital A API endpoint          | `http://hospital-a-api:3000/api/v1`                                                |
| `PORT`             | Server port                      | `8080`                                                                             |

## Running Tests

Run unit tests:

```bash
go test ./tests/...
```

Run with coverage:

```bash
go test -cover ./tests/...
```

## Docker Commands

```bash
# Start all services
docker compose up --build

# Stop all services
docker compose down

# View logs
docker compose logs -f

# Rebuild specific service
docker compose build app
```

## Database Schema

### Staff Table

| Column        | Type      | Description            |
| ------------- | --------- | ---------------------- |
| id            | uint      | Primary key            |
| username      | string    | Unique username        |
| password_hash | string    | Bcrypt hashed password |
| hospital      | string    | Hospital name          |
| created_at    | timestamp | Creation timestamp     |
| updated_at    | timestamp | Update timestamp       |

### Patient Table

| Column         | Type      | Description                           |
| -------------- | --------- | ------------------------------------- |
| id             | uint      | Primary key                           |
| hospital       | string    | Hospital name                         |
| hn             | string    | Hospital number (unique per hospital) |
| national_id    | string    | National ID                           |
| passport_id    | string    | Passport ID                           |
| first_name_th  | string    | Thai first name                       |
| middle_name_th | string    | Thai middle name                      |
| last_name_th   | string    | Thai last name                        |
| first_name_en  | string    | English first name                    |
| middle_name_en | string    | English middle name                   |
| last_name_en   | string    | English last name                     |
| dob            | string    | Date of birth                         |
| phone          | string    | Phone number                          |
| email          | string    | Email address                         |
| gender         | string    | Gender (M/F/O)                        |
| created_at     | timestamp | Creation timestamp                    |
| updated_at     | timestamp | Update timestamp                      |

## API Examples

### cURL Examples

#### Create Staff

```bash
curl -X POST http://localhost/api/v1/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "123456",
    "hospital": "HospitalA"
  }'
```

#### Login

```bash
curl -X POST http://localhost/api/v1/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "123456",
    "hospital": "HospitalA"
  }'
```

#### Search Patient

```bash
# Replace TOKEN with actual JWT token
curl -X POST http://localhost/api/v1/patient/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer TOKEN" \
  -d '{
    "national_id": "1234567890123"
  }'
```

## Architecture

This project follows **Clean Architecture** principles:

1. **Handler Layer** - HTTP handlers, request/response DTOs
2. **Service Layer** - Business logic, validation, orchestration
3. **Repository Layer** - Data access abstraction with interfaces
4. **Model Layer** - Database entities and schemas
5. **Middleware** - Cross-cutting concerns (authentication, logging)

Dependency injection is used throughout to maintain loose coupling and testability.

## Security

- Passwords are hashed using bcrypt
- JWT tokens expire after 72 hours
- All protected endpoints require valid Bearer token
- Staff can only access patients from their own hospital

## Error Handling

The API returns consistent JSON error responses:

```json
{
  "error": "Error message here"
}
```

Common HTTP status codes:

- `200 OK` - Success
- `201 Created` - Resource created
- `400 Bad Request` - Invalid request
- `401 Unauthorized` - Missing or invalid token
- `404 Not Found` - Resource not found
- `409 Conflict` - Duplicate resource
- `500 Internal Server Error` - Server error

## License

MIT License
