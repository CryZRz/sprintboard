# SprintBoard API

A RESTful API built in Go for team project and task management, featuring workspaces, role-based membership, projects, tasks, comments, and JWT authentication with Redis-backed refresh token rotation.

## Features

- **Clean Architecture:** Layered design (`domain`, `usecase`, `repository`, `handler`, `middlewares`, `server`).
- **Authentication & Security:**
  - Password hashing with **Argon2id**.
  - **JWT (HS256)** access and refresh tokens.
  - Refresh token storage and revocation in **Redis**.
  - Security headers, CORS, panic recovery, and structured logging (`log/slog`).
- **Data Persistence:**
  - **PostgreSQL 16** with `pgx/v5` connection pooling.
  - Type-safe SQL queries generated via **sqlc**.
  - Versioned SQL migrations via **golang-migrate**.
- **Workspaces & Collaboration:**
  - Multi-workspace support with `admin`, `member`, and `viewer` roles.
  - Projects scoped to workspaces.
  - Task creation, assignment, status transitions (`todo`, `in_progress`, `done`), and comments.
- **API Documentation:** Interactive **Swagger / OpenAPI** UI available at `/docs/`.

## Tech Stack

- **Language:** Go 1.26+
- **Database:** PostgreSQL 16 (`pgx/v5`, `sqlc`, `golang-migrate`)
- **Cache / Token Store:** Redis 7 (`go-redis/v9`)
- **Auth:** `golang-jwt/jwt/v5`, `golang.org/x/crypto/argon2`
- **Validation:** `go-playground/validator/v10`
- **Docs:** `swaggo/http-swagger`
- **Containerization:** Docker & Docker Compose

## Project Structure

```text
.
├── cmd/api/                  # Application entrypoint (HTTP server & routing)
├── configs/                  # Configuration template
├── docs/                     # Generated Swagger/OpenAPI docs
├── internal/
│   ├── auth/                 # JWT manager, Argon2id hashing, Redis token store
│   ├── cache/                # Redis client setup
│   ├── domain/               # Core entities and domain errors
│   ├── handler/              # HTTP handlers and RFC 7807 error responses
│   ├── logger/               # Structured slog configuration
│   ├── middlewares/          # Auth, recovery, request logging, security headers
│   ├── repository/
│   │   ├── memory/           # In-memory repository implementations (tests)
│   │   └── postgres/         # PostgreSQL repositories, SQL queries & sqlc code
│   ├── server/               # HTTP server with graceful shutdown
│   ├── usecase/              # Business logic orchestration
│   └── validator/            # Struct validation helpers
├── migrations/               # SQL up/down database migrations
├── docker-compose.yml        # PostgreSQL & Redis containers
├── Makefile                  # Common development tasks
└── .env.example              # Environment variable template
```

## Getting Started

### Prerequisites

- [Go 1.26+](https://go.dev/dl/)
- [Docker & Docker Compose](https://docs.docker.com/compose/)
- [golang-migrate CLI](https://github.com/golang-migrate/migrate) (for running migrations)
- [sqlc](https://sqlc.dev/) (optional, for regenerating SQL code)

### 1. Clone the repository

```bash
git clone https://github.com/CryZRz/sprintboard.git
cd sprintboard
```

### 2. Configure environment variables

Copy `.env.example` to `.env` and set your own secure values:

```bash
cp .env.example .env
```

| Variable | Description | Example |
| --- | --- | --- |
| `GO_ENV` | Runtime environment (`development` or `production`) | `development` |
| `DATABASE_URL` | PostgreSQL connection URL | `postgresql://postgres:changeme@localhost:5433/sprintboard?sslmode=disable` |
| `POSTGRES_USER` | PostgreSQL user (Docker Compose) | `postgres` |
| `POSTGRES_PASSWORD` | PostgreSQL password (Docker Compose) | `changeme` |
| `POSTGRES_DB` | PostgreSQL database name (Docker Compose) | `sprintboard` |
| `REDIS_URL` | Redis server address | `localhost:6379` |
| `JWT_SECRET` | Secret key for signing JWTs (**min. 32 bytes**) | *(generate a strong random string)* |

> **Tip:** You can generate a secure `JWT_SECRET` with:
> ```bash
> openssl rand -base64 32
> ```

### 3. Start PostgreSQL & Redis

```bash
make docker-up
```

This starts the `sprintboard_postgres` (port `5433`) and `sprintboard_redis` (port `6379`) containers.

### 4. Apply database migrations

```bash
make migrate-up
```

### 5. Run the API server

```bash
make run
```

The server listens on `http://localhost:8090` by default.
Swagger UI is available at `http://localhost:8090/docs/`.

## API Endpoints

### System
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/health` | No | Health check |
| `GET` | `/ready` | No | Readiness check |
| `GET` | `/docs/` | No | Swagger UI |

### Authentication
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/auth/register` | No | Register a new user and issue tokens |
| `POST` | `/api/v1/auth/login` | No | Authenticate and issue tokens |
| `POST` | `/api/v1/auth/refresh` | No | Rotate refresh token and issue a new pair |
| `POST` | `/api/v1/auth/logout` | No | Revoke a refresh token |

### Workspaces & Members
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/workspaces` | Bearer | Create a workspace (creator becomes `admin`) |
| `GET` | `/api/v1/workspaces` | Bearer | List workspaces for the authenticated user |
| `GET` | `/api/v1/workspaces/{id}` | Bearer | Get workspace details (members only) |
| `POST` | `/api/v1/workspaces/{id}/members` | Bearer | Add a member to a workspace (`admin` only) |
| `GET` | `/api/v1/workspaces/{id}/members` | Bearer | List workspace members |
| `DELETE` | `/api/v1/workspaces/{id}/members/{userID}` | Bearer | Remove a member (`admin` only) |

### Projects
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/projects` | Bearer | Create a project inside a workspace |
| `GET` | `/api/v1/projects/{id}` | Bearer | Get project details |
| `GET` | `/api/v1/workspaces/{id}/projects` | Bearer | List projects in a workspace |

### Tasks
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/tasks` | Bearer | Create a task |
| `GET` | `/api/v1/tasks/{id}` | Bearer | Get task by ID |
| `GET` | `/api/v1/projects/{id}/tasks` | Bearer | List tasks for a project |
| `PUT` | `/api/v1/tasks/{id}/assign` | Bearer | Assign a task to a user |
| `PUT` | `/api/v1/tasks/{id}/status` | Bearer | Update task status |

### Comments
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/tasks/{id}/comments` | Bearer | Add a comment to a task |
| `GET` | `/api/v1/tasks/{id}/comments` | Bearer | List comments for a task |
| `DELETE` | `/api/v1/comments/{id}` | Bearer | Delete a comment |

## Makefile Commands

```bash
make run           # Run the API server
make build         # Compile binary to bin/sprintboard
make test          # Run unit tests with race detector and coverage
make lint          # Run golangci-lint
make migrate-up    # Apply all pending migrations
make migrate-down  # Roll back the last migration
make generate      # Regenerate sqlc and go generate code
make docker-up     # Start PostgreSQL and Redis containers
make docker-down   # Stop containers
make docs          # Regenerate Swagger documentation
```
