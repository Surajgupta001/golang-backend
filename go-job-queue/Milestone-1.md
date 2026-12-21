# Milestone 1 — Project Foundation & Infrastructure

## Overview

Milestone 1 establishes the foundational infrastructure for **Go Job Queue**, a distributed job queue platform built with Go.

The primary objective is to create a reliable application foundation with database connectivity, Redis connectivity, structured logging, configuration management, health monitoring, database migrations, and graceful server shutdown.

This milestone prepares the application for the job management, dispatching, and worker-processing capabilities implemented in later milestones.

## Objectives

- Establish a clean Go project structure.
- Configure environment-based application settings.
- Connect PostgreSQL using `pgxpool`.
- Connect Redis using `go-redis`.
- Implement structured logging using Go's `log/slog`.
- Implement application health and readiness endpoints.
- Configure database migrations using Goose.
- Implement graceful HTTP server shutdown.
- Run PostgreSQL and Redis through Docker Compose.

## Technology Stack

| Technology     | Purpose                                        |
| -------------- | ---------------------------------------------- |
| Go 1.26        | Backend programming language                   |
| PostgreSQL 17  | Primary relational database                    |
| Redis 7        | Queue dispatch and coordination infrastructure |
| pgx/v5         | PostgreSQL driver and connection pool          |
| go-redis/v9    | Redis client                                   |
| Goose          | Database migration management                  |
| log/slog       | Structured logging                             |
| godotenv       | Local environment configuration                |
| Docker Compose | Local infrastructure management                |

## Architecture

```mermaid
flowchart TD
    A[Go API Application] --> B[Configuration]
    A --> C[Structured Logger]
    A --> D[HTTP Server]
    D --> E[Health Handler]
    E --> F[PostgreSQL]
    E --> G[Redis]
    H[Docker Compose] --> F
    H --> G
    I[Goose Migrations] --> F
```

### Architecture Explanation

**1. Configuration Layer**

The configuration package loads application settings from environment variables and an optional `.env` file.

It manages:

- Application environment
- API port
- PostgreSQL connection URL
- Redis address and credentials
- Worker configuration
- Job retry and lease settings

The application validates required configuration values before starting.

**2. PostgreSQL Database**

PostgreSQL is the primary persistent storage system.

The database connection is managed using `pgxpool`, which provides:

- Connection pooling
- Connection reuse
- Database health checks
- Configurable pool limits
- Connection lifecycle management

PostgreSQL will serve as the source of truth for job data.

**3. Redis Infrastructure**

Redis is initialized through the `go-redis/v9` client.

The connection configuration includes:

- Redis address
- Password
- Database number
- Connection pool settings
- Read and write timeouts
- Connection health checks

Redis is prepared for future queue dispatching and worker coordination.

**4. Structured Logging**

The application uses Go's standard `log/slog` package.

Logging behavior depends on the application environment:

- Development: Human-readable text logs.
- Production: Structured JSON logs.

This makes application events and errors easier to investigate.

**5. Health Monitoring**

The health handler provides two endpoints.

| Endpoint            | Purpose                                            |
| ------------------- | -------------------------------------------------- |
| `GET /health/live`  | Checks whether the API process is alive            |
| `GET /health/ready` | Checks whether required dependencies are available |

The liveness endpoint does not depend on PostgreSQL or Redis.

The readiness endpoint checks PostgreSQL and Redis using context-based timeouts.

**6. Graceful Shutdown**

The API listens for operating-system shutdown signals.

When a shutdown signal is received:

1. The application detects the signal.
2. The HTTP server begins graceful shutdown.
3. Existing HTTP requests are allowed to finish within the configured timeout.
4. Database and Redis resources are closed.

This prevents abrupt application termination during normal shutdown.

## Project Structure

```text
go-job-queue/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── scheduler/
│       └── main.go
│
├── internal/
│   ├── config/
│   │   └── config.go
│   │
│   ├── handler/
│   │   └── health_handler.go
│   │
│   └── platform/
│       ├── database/
│       │   └── postgres.go
│       ├── cache/
│       │   └── redis.go
│       └── logger/
│           └── logger.go
│
├── migrations/
│   └── 000001_create_core_tables.sql
│
├── deployments/
│   └── docker/
│
├── tests/
│   ├── integration/
│   └── load/
│
├── docs/
├── scripts/
│
├── .env.example
├── .gitignore
├── compose.yaml
├── Dockerfile
├── Makefile
├── go.mod
└── README.md
```

_Note: The worker and scheduler directories are part of the planned project structure; their processing functionality is implemented in later milestones._

## Database Schema

The initial Goose migration creates the core database tables required by the job queue platform.

| Table              | Responsibility                                         |
| ------------------ | ------------------------------------------------------ |
| `queues`           | Stores available job queues                            |
| `jobs`             | Stores job definitions, payloads, and execution states |
| `job_attempts`     | Stores individual execution attempts                   |
| `outbox_events`    | Stores events awaiting dispatch                        |
| `idempotency_keys` | Prevents duplicate job creation                        |
| `workers`          | Stores worker registration and heartbeat information   |

### Job Statuses

The database supports these job statuses:

- `queued`
- `running`
- `retry_wait`
- `completed`
- `dead`
- `cancelled`

These statuses establish the foundation for the job lifecycle.

## Docker Infrastructure

Docker Compose starts PostgreSQL and Redis locally.

Start services:

```powershell
docker compose up -d
```

Check running containers:

```powershell
docker compose ps
```

View logs:

```powershell
docker compose logs -f
```

Stop services without deleting persistent data:

```powershell
docker compose down
```

## Environment Configuration

Create a local `.env` file based on `.env.example`.

Example:

```env
APP_ENV=development
API_PORT=8080

DATABASE_URL=postgres://jobqueue:jobqueue_dev@localhost:5432/jobqueue?sslmode=disable

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

WORKER_ID=worker-local-1
WORKER_CONCURRENCY=10

JOB_DEFAULT_MAX_ATTEMPTS=5
JOB_LEASE_SECONDS=60
JOB_HEARTBEAT_SECONDS=15
```

Use the actual credentials and host port configured in your Docker Compose environment.

Do not commit `.env` or production secrets to Git.

## Database Migrations

Goose is used to manage database schema changes.

Apply migrations:

```powershell
goose -dir migrations postgres "$env:DATABASE_URL" up
```

Check migration status:

```powershell
goose -dir migrations postgres "$env:DATABASE_URL" status
```

Roll back the latest migration:

```powershell
goose -dir migrations postgres "$env:DATABASE_URL" down
```

## Running the Application

Start infrastructure:

```powershell
docker compose up -d
```

Start the API:

```powershell
go run ./cmd/api
```

The API listens on the configured port, which defaults to `8080`.

## Health API Documentation

### Liveness Check

```http
GET /health/live
```

Successful response:

```json
{
  "status": "alive"
}
```

HTTP status: `200 OK`

### Readiness Check

```http
GET /health/ready
```

Successful response:

```json
{
  "status": "ready"
}
```

HTTP status: `200 OK`

If a required dependency is unavailable, the endpoint returns `503 Service Unavailable`.

## Verification

Format Go source files:

```powershell
go fmt ./...
```

Resolve dependencies:

```powershell
go mod tidy
```

Run tests:

```powershell
go test ./...
```

Build all packages:

```powershell
go build ./...
```

## Milestone 1 Deliverables

- Go backend project foundation.
- Environment-based configuration.
- PostgreSQL connection pooling.
- Redis client initialization.
- Structured application logging.
- Database migration foundation.
- Health and readiness monitoring.
- Docker-based local infrastructure.
- Graceful HTTP server shutdown.

## Outcome

Milestone 1 provides the infrastructure foundation required to build a distributed job queue system.

The application can initialize its dependencies, expose health endpoints, and shut down gracefully.

**Next Milestone:** Job Management System — implementing job creation, retrieval, listing, validation, pagination, idempotency, and transactional outbox event creation.
