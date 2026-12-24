# Reservation API

A RESTful reservation management system built with Go. This project provides a backend service for managing room reservations, user authentication, availability, and payment workflows.

The application is designed with a layered architecture and includes features such as JWT authentication, refresh token rotation, role-based access control, booking management, and background workers.

## Features

- **Authentication & Authorization**
  - User registration and login.
  - JWT-based authentication.
  - Access token and refresh token management.
  - Refresh token rotation and reuse detection.
  - Logout and token revocation.
  - Role-based access control.

- **Room Management**
  - Create, retrieve, update, and delete rooms.
  - Room type management.
  - Room availability management.

- **Reservation Management**
  - Create and manage room reservations.
  - Check room availability.
  - Prevent overlapping reservations.
  - Transaction-based booking operations.
  - Booking cancellation.
  - Automatic expiration of pending reservations.
  - Automatic completion of past reservations.

- **Payment Management**
  - Payment processing workflow.
  - Bank transfer payment method.
  - Payment status management.
  - Refund management.

- **Security & Middleware**
  - Request validation.
  - Rate limiting using Redis.
  - CORS configuration.
  - Security headers.
  - Request ID tracking.
  - Structured logging.

- **Infrastructure & Reliability**
  - PostgreSQL connection pooling.
  - Redis integration.
  - Database health checks.
  - Graceful shutdown.
  - Background workers.
  - Docker and Docker Compose support.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend programming language |
| Gin | HTTP web framework |
| GORM | ORM |
| PostgreSQL | Relational database |
| Redis | Rate limiting and caching infrastructure |
| JWT | Authentication |
| Docker | Application containerization |
| Docker Compose | Local development environment |
| golang-migrate | Database migrations |
| Swagger | API documentation |

## Project Structure

```text
reservation/
├── internal/
│   ├── config/
│   ├── database/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── redis/
│   ├── repository/
│   ├── route/
│   ├── service/
│   └── validation/
├── migrations/
├── docs/
├── tests/
│   └── integration/
├── docker-compose.yaml
├── docker-compose.dev.yaml
├── Dockerfile
├── Dockerfile.dev
├── Makefile
├── main.go
└── go.mod
```

## Architecture

The application follows a layered architecture to separate responsibilities and make the codebase easier to maintain.

```text
Client
  |
  v
Gin Router
  |
  v
Middleware
  |
  v
Handler
  |
  v
Service
  |
  v
Repository
  |
  v
PostgreSQL
```

- **Handler:** Handles HTTP requests, validates input, and returns API responses.
- **Service:** Contains application business logic and reservation rules.
- **Repository:** Handles database operations.
- **Model:** Defines application data structures.
- **Middleware:** Handles authentication, authorization, rate limiting, request logging, and security.

## Getting Started

### Prerequisites

Make sure the following tools are installed:

- Go
- Docker Engine
- Docker Compose
- Git

### Installation

Clone the repository:

```bash
git clone <repository-url>
cd reservation
```

Create your environment configuration:

```bash
cp .env.example .env
```

Configure the required environment variables in `.env`.

### Running with Docker

Build and start the development environment:

```bash
docker compose \
  -f docker-compose.yaml \
  -f docker-compose.dev.yaml \
  up -d --build
```

Check running containers:

```bash
docker compose \
  -f docker-compose.yaml \
  -f docker-compose.dev.yaml \
  ps
```

View application logs:

```bash
docker compose \
  -f docker-compose.yaml \
  -f docker-compose.dev.yaml \
  logs -f app
```

### Database Migrations

Apply database migrations:

```bash
make migrate-up
```

Migration commands are available through the Makefile.

## API Documentation

Swagger is available after starting the application:

```text
http://localhost:8080/swagger/index.html
```

The API uses JSON for request and response payloads.

Protected endpoints require a valid access token in the Authorization header:

```text
Authorization: Bearer <access_token>
```

## Health Checks

The application provides health check endpoints:

| Endpoint | Description |
|---|---|
| `GET /health/live` | Checks whether the application is running. |
| `GET /health/ready` | Checks whether the application is ready to handle requests, including database connectivity. |

## Testing

Run unit tests:

```bash
go test ./internal/service -v
```

Run integration tests:

```bash
go test ./tests/integration -v
```

Integration tests use a dedicated test database and Redis database to avoid affecting development data.

## Environment Variables

Application configuration is managed through environment variables.

Refer to `.env.example` for the required configuration, including:

- Database connection URL.
- JWT secret.
- Gin mode.
- Trusted proxies.
- Allowed origins.
- Redis connection settings.

Do not commit `.env` files or production secrets to version control.

## License

This project is developed for learning purposes and as a backend engineering portfolio project.