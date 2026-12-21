# Milestone 2 — Job Management System

## Overview

Milestone 2 implements the core **Job Management System** for Go Job Queue.

It introduces the job domain model, PostgreSQL repository, service layer, HTTP handlers, request validation, pagination, filtering, and idempotent job creation.

The main objective is to allow clients to submit jobs through REST APIs, persist them reliably in PostgreSQL, retrieve their details, and list jobs using filters and pagination.

A transactional outbox pattern is also introduced to ensure that job creation and its corresponding dispatch event are committed atomically.

## Objectives

- Implement the job domain model.
- Define supported job statuses.
- Build the PostgreSQL job repository.
- Implement job creation and retrieval.
- Implement job listing with pagination.
- Support filtering by queue and status.
- Implement queue listing.
- Add request validation.
- Implement idempotency-key support.
- Insert outbox events transactionally.
- Return consistent JSON API responses.
- Test successful and unsuccessful API requests.

## Technology Stack

| Technology    | Purpose                           |
| ------------- | --------------------------------- |
| Go 1.26       | Backend implementation            |
| PostgreSQL    | Persistent job storage            |
| pgxpool       | Database connection pooling       |
| Redis         | Future dispatch infrastructure    |
| Google UUID   | Job identifiers                   |
| encoding/json | JSON serialization and validation |
| net/http      | REST API routing and handlers     |
| Goose         | Database migrations               |

## Architecture

```mermaid
flowchart TD
    A[API Client / Postman] --> B[HTTP Handler]
    B --> C[Job Service]
    C --> D[Job Repository]
    D --> E[(PostgreSQL)]
    E --> F[Jobs Table]
    E --> G[Idempotency Keys]
    E --> H[Outbox Events]
    E --> I[Queues Table]
```

### Request Flow Explanation

**1. API Client**

A client sends an HTTP request to create or retrieve a job.

For example, a client can submit an invoice-processing job with a JSON payload.

**2. HTTP Handler**

The handler receives the HTTP request and:

- Decodes the JSON body.
- Rejects unknown JSON fields.
- Validates the request structure.
- Extracts the idempotency key.
- Calls the job service.
- Returns the appropriate HTTP response.

**3. Job Service**

The service contains application-level business logic.

It validates:

- Queue name
- Job type
- JSON payload
- Priority range
- Maximum attempts
- Idempotency-key length
- Pagination parameters
- Supported job statuses

It then delegates database operations to the repository.

**4. PostgreSQL Repository**

The repository handles database operations using `pgxpool`.

Its responsibilities include:

- Creating jobs.
- Retrieving jobs by UUID.
- Listing jobs.
- Filtering jobs.
- Counting matching jobs.
- Listing available queues.
- Managing database transactions.

**5. Transactional Outbox**

During job creation, three related operations are performed within one PostgreSQL transaction:

1. Insert the job into `jobs`.
2. Insert the idempotency key when supplied.
3. Insert the `job.created` event into `outbox_events`.

The transaction commits only when all required operations succeed.

This prevents a committed job from being left without its corresponding outbox event.

Redis publishing is intentionally deferred to Milestone 3.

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
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── domain/
│   │   └── job.go
│   │
│   ├── handler/
│   │   ├── health_handler.go
│   │   └── job_handler.go
│   │
│   ├── repository/
│   │   └── postgres/
│   │       └── job_repository.go
│   │
│   ├── service/
│   │   └── job_service.go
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
├── tests/
│   ├── integration/
│   └── load/
│
├── deployments/
│   └── docker/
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

## Domain Model

The domain layer defines the main entities used throughout the application.

### Job

A job represents a unit of work that needs to be processed.

Its main fields include:

| Field          | Description                      |
| -------------- | -------------------------------- |
| `id`           | Unique UUID of the job           |
| `queue_name`   | Queue to which the job belongs   |
| `job_type`     | Type of work to execute          |
| `payload`      | JSON input data                  |
| `status`       | Current job status               |
| `priority`     | Job scheduling priority          |
| `attempts`     | Number of execution attempts     |
| `max_attempts` | Maximum permitted attempts       |
| `available_at` | Earliest eligible execution time |
| `last_error`   | Most recent execution error      |
| `result`       | Job execution result             |
| `created_at`   | Creation timestamp               |
| `updated_at`   | Last update timestamp            |
| `completed_at` | Completion timestamp             |

### Supported Job Statuses

| Status       | Description                          |
| ------------ | ------------------------------------ |
| `queued`     | Job is waiting for processing        |
| `running`    | Job is being processed               |
| `retry_wait` | Job is waiting for another attempt   |
| `completed`  | Job finished successfully            |
| `dead`       | Job exhausted its permitted attempts |
| `cancelled`  | Job was cancelled                    |

The status values are defined in the domain layer and constrained by the PostgreSQL schema.

## REST API Documentation

Base URL:

```text
http://localhost:8080
```

### 1. Health Check

**GET** `/health/live`

Checks whether the API process is running.

Response:

```json
{
  "status": "alive"
}
```

HTTP status: `200 OK`

### 2. Readiness Check

**GET** `/health/ready`

Checks the availability of PostgreSQL and Redis.

Response:

```json
{
  "status": "ready"
}
```

HTTP status: `200 OK`

### 3. Create Job

**POST** `/api/v1/jobs`

Creates a new job.

Headers:

```http
Content-Type: application/json
Idempotency-Key: invoice-1001
```

Request body:

```json
{
  "queue_name": "default",
  "job_type": "invoice.process",
  "payload": {
    "invoice_id": "INV-1001",
    "customer_id": "CUST-101"
  },
  "priority": 5,
  "max_attempts": 3
}
```

Successful response:

```json
{
  "data": {
    "id": "YOUR-JOB-UUID",
    "queue_name": "default",
    "job_type": "invoice.process",
    "status": "queued",
    "priority": 5,
    "attempts": 0,
    "max_attempts": 3
  },
  "meta": {
    "idempotent_replay": false
  }
}
```

HTTP status: `201 Created`

The `idempotent_replay` field indicates whether an existing job was returned for a repeated idempotency key.

### 4. Retrieve Job

**GET** `/api/v1/jobs/{id}`

Retrieves an individual job using its UUID.

Example:

```http
GET /api/v1/jobs/YOUR-JOB-UUID
```

Successful response:

```json
{
  "data": {
    "id": "YOUR-JOB-UUID",
    "queue_name": "default",
    "job_type": "invoice.process",
    "status": "queued"
  }
}
```

HTTP status: `200 OK`

If the job does not exist, the API returns `404 Not Found`.

### 5. List Jobs

**GET** `/api/v1/jobs`

Returns a paginated list of jobs.

Query parameters:

| Parameter | Description            | Default      |
| --------- | ---------------------- | ------------ |
| `limit`   | Maximum number of jobs | 20           |
| `offset`  | Number of jobs to skip | 0            |
| `queue`   | Filter by queue name   | All queues   |
| `status`  | Filter by job status   | All statuses |

Example:

```http
GET /api/v1/jobs?limit=20&offset=0
```

Filter by status:

```http
GET /api/v1/jobs?status=queued
```

Filter by queue:

```http
GET /api/v1/jobs?queue=emails
```

Combine filters:

```http
GET /api/v1/jobs?queue=default&status=queued&limit=10&offset=0
```

Response:

```json
{
  "data": [],
  "pagination": {
    "total": 0,
    "limit": 20,
    "offset": 0
  }
}
```

### 6. List Queues

**GET** `/api/v1/queues`

Returns the available queues.

Example response:

```json
{
  "data": [
    {
      "name": "default",
      "max_concurrency": 10
    },
    {
      "name": "emails",
      "max_concurrency": 10
    },
    {
      "name": "reports",
      "max_concurrency": 10
    }
  ]
}
```

The response includes the queue creation timestamp as well.

## Idempotency

Idempotency prevents repeated client requests from creating duplicate jobs.

The client provides an `Idempotency-Key` header:

```http
Idempotency-Key: invoice-1001
```

The application checks the `idempotency_keys` table.

If the key already exists, the original job is returned instead of creating another job.

Expected behavior:

| Scenario                          | HTTP status | Result                |
| --------------------------------- | ----------- | --------------------- |
| First request                     | 201         | Job created           |
| Repeated request                  | 200         | Existing job returned |
| Same key with a different payload | 200         | Existing job returned |

The current implementation treats the idempotency key as the request identity. It does not compare the payload of repeated requests.

## Transactional Outbox Pattern

The outbox pattern provides reliable coordination between database job creation and future queue publishing.

When a job is created, its corresponding event is inserted into `outbox_events` within the same database transaction.

Example event:

```json
{
  "job_id": "YOUR-JOB-UUID",
  "queue_name": "default",
  "job_type": "invoice.process"
}
```

Event type:

```text
job.created
```

### Why use the Outbox Pattern?

Without an outbox, the application could save a job in PostgreSQL but fail before publishing it to Redis.

The outbox ensures that the job and its dispatch event are persisted atomically.

A separate dispatcher will publish pending events to Redis in Milestone 3.

## Validation and Error Handling

The service validates incoming job requests before inserting them into PostgreSQL.

Examples of validation rules:

- Queue name is required.
- Job type is required.
- Job type cannot exceed 150 characters.
- Queue name cannot exceed 100 characters.
- Payload must contain valid JSON.
- Priority must be between -100 and 100.
- Maximum attempts must be between 1 and 100.
- Idempotency key cannot exceed 255 characters.
- Pagination limit must be between 1 and 100.
- Pagination offset cannot be negative.
- Status must be supported.

### HTTP Error Responses

| Status | Meaning                             |
| ------ | ----------------------------------- |
| `400`  | Invalid request or validation error |
| `404`  | Job not found                       |
| `500`  | Unexpected internal error           |

Example:

```json
{
  "error": {
    "code": "job_not_found",
    "message": "Job does not exist"
  }
}
```

## Running the Application

Start PostgreSQL and Redis:

```powershell
docker compose up -d
```

Run the API:

```powershell
go run ./cmd/api
```

Default API address:

```text
http://localhost:8080
```

## Testing with Postman

Create a Postman collection named:

```text
Go Job Queue API
```

Recommended requests:

| Method | Endpoint                     | Purpose          |
| ------ | ---------------------------- | ---------------- |
| GET    | `/health/live`               | Liveness         |
| GET    | `/health/ready`              | Readiness        |
| GET    | `/api/v1/queues`             | List queues      |
| POST   | `/api/v1/jobs`               | Create job       |
| GET    | `/api/v1/jobs/{id}`          | Retrieve job     |
| GET    | `/api/v1/jobs`               | List jobs        |
| GET    | `/api/v1/jobs?status=queued` | Filter by status |
| GET    | `/api/v1/jobs?queue=default` | Filter by queue  |

For idempotency testing, send the same POST request twice with the same `Idempotency-Key`.

## Verification Commands

Format source files:

```powershell
go fmt ./...
```

Resolve dependencies:

```powershell
go mod tidy
```

Run all Go tests:

```powershell
go test ./...
```

Build all packages:

```powershell
go build ./...
```

## Test Results

The API test run reported the following results:

| Test                     | Reported result |
| ------------------------ | --------------- |
| Liveness endpoint        | 200 OK          |
| Readiness endpoint       | 200 OK          |
| Queue listing            | 200 OK          |
| Job creation             | 201 Created     |
| Idempotency replay       | 200 OK          |
| Job retrieval            | 200 OK          |
| Job listing              | 200 OK          |
| Pagination and filtering | Passed          |
| Missing job              | 404 Not Found   |
| Invalid JSON             | 400 Bad Request |
| Invalid queue            | 400 Bad Request |
| Invalid priority         | 400 Bad Request |
| Invalid UUID             | 400 Bad Request |
| Invalid limit            | 400 Bad Request |
| Invalid status           | 400 Bad Request |

### Test Database Data

The reported test run created three queued jobs:

- One in the `emails` queue.
- One in the `default` queue.
- One in the `reports` queue.

The reported database verification also showed three jobs and three idempotency keys.

These are results from the API test run, not a claim that every Go unit or integration test has been independently executed.

## Design Decisions

**PostgreSQL as the source of truth**

Job records and outbox events are persisted in PostgreSQL.

**Repository pattern**

Database operations are isolated from business logic, making the application easier to maintain and extend.

**Service layer**

Business validation is kept separate from HTTP request handling.

**UUID identifiers**

Jobs use UUID identifiers for unique identification.

**Transactional job creation**

The job, optional idempotency key, and outbox event are written atomically.

**At-least-once processing as the target**

The future dispatcher and worker system will use at-least-once delivery. Job handlers must be designed to be idempotent. Exactly-once execution is not guaranteed.

## Milestone 2 Deliverables

- Job domain model.
- Job status definitions.
- PostgreSQL repository.
- Job service layer.
- REST API handlers.
- Job creation API.
- Job retrieval API.
- Paginated job listing.
- Queue and status filtering.
- Queue listing API.
- Request validation.
- Consistent JSON error responses.
- Idempotency-key handling.
- Transactional outbox event insertion.
- Postman API verification.

## Outcome

Milestone 2 establishes the core job management functionality.

Clients can create jobs, retrieve jobs, list jobs, filter by queue and status, and avoid duplicate creation through idempotency keys.

The transactional outbox prepares the system for reliable Redis dispatching.

**Next Milestone:** Milestone 3 — Transactional Outbox Dispatcher and Reliable Redis Publishing.
