# Go Backend Development --- Learning Guide

A practical, beginner-to-advanced guide to learning Go for backend
engineering. This guide uses the Go standard library (`net/http`) first,
PostgreSQL for persistence, and a project-based approach. The running
example is **GoTask API**, a task-management backend that will grow from
a simple HTTP server into a production-style service.

> **Learning rule:** understand the standard library before adding
> frameworks. Start with `net/http`; learn Gin later when you understand
> handlers, routing, middleware, request lifecycles, and HTTP semantics.

---

## Table of contents

1.  [What backend development means](#1-what-backend-development-means)
2.  [How an HTTP request travels through a
    backend](#2-how-an-http-request-travels-through-a-backend)
3.  [The Go project and module](#3-the-go-project-and-module)
4.  [Go program structure](#4-go-program-structure)
5.  [The HTTP server](#5-the-http-server)
6.  [Handlers, requests, and
    responses](#6-handlers-requests-and-responses)
7.  [Routing with ServeMux](#7-routing-with-servemux)
8.  [JSON in APIs](#8-json-in-apis)
9.  [HTTP methods and status codes](#9-http-methods-and-status-codes)
10. [A complete Lesson 1 server](#10-a-complete-lesson-1-server)
11. [How to run and test the server](#11-how-to-run-and-test-the-server)
12. [Go concepts used in backend
    code](#12-go-concepts-used-in-backend-code)
13. [Good practices and common
    mistakes](#13-good-practices-and-common-mistakes)
14. [How the project will grow](#14-how-the-project-will-grow)
15. [PostgreSQL preview](#15-postgresql-preview)
16. [Learning roadmap](#16-learning-roadmap)
17. [Exercises and review checklist](#17-exercises-and-review-checklist)
18. [Useful commands and resources](#18-useful-commands-and-resources)

---

## 1. What backend development means

A backend is the server-side part of an application. It receives
requests from clients, applies business rules, reads or writes data, and
sends responses.

A client can be: - A browser running React or Next.js. - A mobile
application built with React Native or another framework. - Another
backend service. - A command-line program or an automated integration.

A typical backend is responsible for:

---

Responsibility What it means Example

---

HTTP handling Receive and answer `GET /api/tasks`
network requests

Business logic Enforce application A completed task cannot
rules be completed again

Data access Read and write Save a task in
persistent data PostgreSQL

Authentication Establish who the Verify a login session
caller is or token

Authorization Decide what the caller Only the task owner can
may do delete it

Validation Reject invalid input A task title cannot be
empty

Observability Make behavior Logs, metrics, traces
diagnosable

Reliability Handle failures safely Timeouts, graceful
shutdown

---

### Frontend versus backend

The frontend presents an interface and sends requests. The backend owns
trusted business rules and protected data.

Never rely on the frontend alone to enforce permissions, prices, account
balances, or ownership. A user can modify a client request. The backend
must validate every important rule.

### Where Go is useful

Go is commonly used for: - REST and gRPC APIs. - Network services and
gateways. - Concurrent workers and job processors. - Cloud
infrastructure and developer tools. - Microservices and internal
platform services.

Go is a good fit when you want a compiled language, a straightforward
deployment artifact, a strong standard library, and practical
concurrency support.

---

## 2. How an HTTP request travels through a backend

Suppose a React application requests:

```http
GET /api/health HTTP/1.1
Host: localhost:8080
Accept: application/json
```

The flow is:

1.  The client connects to the server's host and port.
2.  The HTTP server reads the request.
3.  A router matches the method and path.
4.  The matching handler runs.
5.  The handler performs work and prepares a response.
6.  The server sends a status code, headers, and response body.
7.  The client reads the response.

Example response:

```http
HTTP/1.1 200 OK
Content-Type: application/json

{"message":"Go backend is running","status":"healthy"}
```

A response has three important parts:

- **Status code:** the result category, such as `200 OK` or
  `404 Not Found`.
- **Headers:** metadata, such as `Content-Type`.
- **Body:** the actual content, often JSON.

### What is an endpoint?

An endpoint is an API operation identified by an HTTP method and a URL
path.

For example, `GET /api/tasks` and `POST /api/tasks` are different
operations even though they share the same path.

### What is a port?

A port identifies a network service on a machine. In `localhost:8080`,
`localhost` is the local machine and `8080` is the port on which the
application listens.

Use a configurable port in real applications rather than scattering a
hardcoded value throughout the code.

---

## 3. The Go project and module

Create the project:

```powershell
cd C:\Programming\GO
mkdir go-task-api
cd go-task-api
go mod init go-task-api
code .
```

The initial structure:

```text
go-task-api/
├── go.mod
└── main.go
```

### What is `go.mod`?

`go.mod` declares the module path and the Go version or dependency
requirements for the project. A module is Go's unit for dependency and
version management.

Example:

```go
module go-task-api

go 1.XX
```

The exact Go version is generated by your installed toolchain. Do not
copy `1.XX` literally.

### What is `go.sum`?

When external modules are added, Go records checksums in `go.sum` so
dependency content can be verified. It may not exist in a project that
has no external dependencies yet.

### What does `package main` mean?

A Go source file belongs to a package. `package main` identifies a
program intended to build as an executable.

### What does `func main()` do?

For an executable Go program, `main()` is the entry point. The program
begins running there.

---

## 4. Go program structure

Consider:

```go
package main

import (
    "log"
    "net/http"
)

func main() {
    log.Println("Starting server")
    _ = http.ListenAndServe(":8080", nil)
}
```

### `package`

```go
package main
```

Packages organize related code and control which identifiers are visible
outside a package. A package name is not necessarily the same thing as
its directory name, though they commonly align.

### `import`

```go
import (
    "log"
    "net/http"
)
```

Imports make packages available to the current file: - `log` provides
simple logging functions. - `net/http` provides HTTP client and server
functionality.

The Go compiler rejects unused imports. This is intentional: remove
imports you do not use.

### Functions

```go
func greet(name string) string {
    return "Hello, " + name
}
```

A function groups reusable behavior. It can accept parameters and return
values. In backend applications, functions commonly represent handlers,
validation routines, business operations, and data-access operations.

### Variables and short declarations

```go
var port string = ":8080"
message := "server started"
```

Use `:=` inside functions when declaring and initializing a local
variable. Use `var` when you need an explicit declaration or a
zero-valued variable.

### Structs

A struct groups fields into one type:

```go
type Task struct {
    ID    int64
    Title string
    Done  bool
}
```

Use structs to represent domain objects, request payloads, response
payloads, and configuration.

### Pointers

A pointer stores the address of a value:

```go
func updateTitle(task *Task, title string) {
    task.Title = title
}
```

Pointers are useful when a function should modify an existing value or
when copying a large value would be undesirable. Go automatically
dereferences pointers for field access in cases like `task.Title`.

### Errors

Go commonly returns errors as explicit values:

```go
func findTask(id int64) (Task, error) {
    if id <= 0 {
        return Task{}, fmt.Errorf("invalid task ID")
    }

    return Task{ID: id, Title: "Learn Go"}, nil
}
```

Callers should inspect errors and decide what to do. At an HTTP
boundary, translate internal errors into appropriate HTTP responses. Do
not expose database details, stack traces, or secrets to clients.

---

## 5. The HTTP server

The `net/http` package is Go's standard HTTP toolkit.

The simplest server:

```go
package main

import (
    "log"
    "net/http"
)

func main() {
    log.Println("Listening on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### `http.ListenAndServe`

```go
http.ListenAndServe(":8080", handler)
```

It starts an HTTP server on the given address and sends incoming
requests to the supplied handler. It normally blocks while the server
runs. If it stops with an error, it returns that error.

`log.Fatal` logs the error and exits the program. It is acceptable for a
small learning program, but production applications should generally
manage server startup and shutdown explicitly.

### Why use `http.Server`?

A server value lets you configure behavior such as timeouts:

```go
server := &http.Server{
    Addr:              ":8080",
    Handler:           mux,
    ReadHeaderTimeout: 5 * time.Second,
}
```

Timeouts help protect a server from clients that connect but do not send
request headers promptly. Production services should consider
appropriate read, write, idle, and header timeouts based on the API's
behavior.

### Why not use `:8080` forever?

A deployed application may receive its port from an environment variable
or hosting platform. Configuration should be external to the code so the
same binary can run in local, test, and production environments.

---

## 6. Handlers, requests, and responses

An HTTP handler is code that handles an HTTP request.

The core handler function shape is:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // Handle the request.
}
```

### `http.ResponseWriter`

`w` is the response writer. Use it to: - Set response headers. - Set the
status code. - Write response bytes.

Example:

```go
func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome to GoTask API"))
}
```

`[]byte` is a byte slice. HTTP response bodies are written as bytes.

### `*http.Request`

`r` contains the incoming request: - `r.Method`: HTTP method. -
`r.URL.Path`: URL path. - `r.URL.Query()`: query parameters. -
`r.Header`: request headers. - `r.Body`: request body. - `r.Context()`:
request-scoped context.

Example:

```go
func inspectHandler(w http.ResponseWriter, r *http.Request) {
    log.Println("Method:", r.Method)
    log.Println("Path:", r.URL.Path)
    w.WriteHeader(http.StatusOK)
}
```

### Response writing order

Set headers before writing the response. Set the status before writing
the body. If you write the body first, Go may implicitly commit a
success status and headers.

```go
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusOK)
_, err := w.Write([]byte(`{"ok":true}`))
if err != nil {
    log.Println("write response:", err)
}
```

For JSON, prefer `json.NewEncoder(w).Encode(value)`.

### Do not confuse request and response

- `r` is what the client sent.
- `w` is how the server replies.

This distinction is central to all HTTP handler code.

---

## 7. Routing with ServeMux

A router matches incoming requests to handlers.

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /api/health", healthHandler)
```

Modern Go versions support method-aware patterns in `ServeMux`. The
pattern above matches GET requests for `/api/health`.

### What is `http.NewServeMux()`?

It creates a request multiplexer (router). The multiplexer selects a
handler based on the request path and, with method-aware patterns, the
HTTP method.

### Why use a router?

Without routing, one large handler may contain many `if` statements
checking paths and methods. A router keeps endpoint registration
organized and makes the application easier to extend.

### Exact path and wildcard routes

A route can match a path such as:

```go
mux.HandleFunc("GET /api/tasks/{id}", getTaskHandler)
```

The handler can read the path value:

```go
id := r.PathValue("id")
```

Validate and parse it before using it. Never assume a URL value is valid
just because it appears in a path.

### Route design

Prefer resource-oriented paths:

```text
GET    /api/tasks
POST   /api/tasks
GET    /api/tasks/{id}
PATCH  /api/tasks/{id}
DELETE /api/tasks/{id}
```

---

## 8. JSON in APIs

JSON is a common format for exchanging structured data between frontend
and backend applications.

Go's standard `encoding/json` package converts between Go values and
JSON.

### Struct tags

```go
type User struct {
    ID    int64  `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

The tags define JSON field names. Without tags, exported Go fields are
encoded using their Go field names by default.

### Encode a Go value as JSON

```go
user := User{
    ID:    1,
    Name:  "Suraj",
    Email: "suraj@example.com",
}

w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusOK)

if err := json.NewEncoder(w).Encode(user); err != nil {
    log.Println("encode response:", err)
}
```

`json.NewEncoder(w)` creates an encoder that writes to the response
writer. `Encode` serializes the value and writes a newline-terminated
JSON value.

### Decode JSON from a request

For a POST endpoint, a client may send:

```json
{
  "title": "Learn Go",
  "description": "Build my first API"
}
```

Define a request type:

```go
type CreateTaskRequest struct {
    Title       string `json:"title"`
    Description string `json:"description"`
}
```

Decode it:

```go
var input CreateTaskRequest

decoder := json.NewDecoder(r.Body)
decoder.DisallowUnknownFields()

if err := decoder.Decode(&input); err != nil {
    http.Error(w, "Invalid JSON body", http.StatusBadRequest)
    return
}
```

Then validate the fields. JSON decoding only checks whether the body can
be decoded into the type; it does not guarantee that the values satisfy
your business rules.

For robust APIs, also consider: - Limiting request body size with
`http.MaxBytesReader`. - Rejecting unexpected extra JSON values after
the first object. - Validating required fields and lengths. - Returning
consistent JSON error objects rather than plain text.

### Why use separate request and response structs?

A database model may contain internal fields such as password hashes,
audit metadata, or private flags. Do not automatically serialize
database models to clients. Define explicit API request and response
types so you control what is accepted and exposed.

---

## 9. HTTP methods and status codes

### HTTP methods

Method Typical use Example

---

GET Read a resource `GET /api/tasks`
POST Create a resource or trigger an operation `POST /api/tasks`
PUT Replace a resource `PUT /api/tasks/42`
PATCH Partially update a resource `PATCH /api/tasks/42`
DELETE Remove a resource `DELETE /api/tasks/42`

GET should not change server state. PUT is generally used for
replacement and is intended to be idempotent. PATCH applies a partial
modification. POST is commonly used to create a resource.

### Status codes

---

Code Name When to use

---

200 OK Request succeeded and a
response body is
returned

201 Created A resource was created

202 Accepted Work was accepted for
asynchronous processing

204 No Content Request succeeded with
no response body

400 Bad Request Invalid request syntax
or input

401 Unauthorized Authentication is
missing or invalid

403 Forbidden Caller is authenticated
but lacks permission

404 Not Found Resource or route does
not exist

405 Method Not Allowed Path exists but method
is unsupported

409 Conflict Request conflicts with
current resource state

422 Unprocessable Content Syntax is valid but
semantic validation
fails (when used by the
API)

429 Too Many Requests Rate limit exceeded

500 Internal Server Error Unexpected server-side
failure

503 Service Unavailable Service cannot
currently handle the
request

---

Use status codes consistently. Do not return `200 OK` for every outcome.

---

## 10. A complete Lesson 1 server

Create `main.go`:

```go
package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"
)

type HealthResponse struct {
    Message string `json:"message"`
    Status  string `json:"status"`
}

type AboutResponse struct {
    Name      string `json:"name"`
    Language  string `json:"language"`
    Framework string `json:"framework"`
    Version   string `json:"version"`
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)

    if _, err := w.Write([]byte("Welcome to GoTask API!")); err != nil {
        log.Println("write home response:", err)
    }
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    response := HealthResponse{
        Message: "Go backend is running successfully",
        Status:  "healthy",
    }

    writeJSON(w, http.StatusOK, response)
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
    response := AboutResponse{
        Name:      "GoTask API",
        Language:  "Go",
        Framework: "net/http",
        Version:   "1.0.0",
    }

    writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    if err := json.NewEncoder(w).Encode(data); err != nil {
        log.Println("encode JSON response:", err)
    }
}

func main() {
    mux := http.NewServeMux()

    mux.HandleFunc("GET /", homeHandler)
    mux.HandleFunc("GET /api/health", healthHandler)
    mux.HandleFunc("GET /api/about", aboutHandler)

    server := &http.Server{
        Addr:              ":8080",
        Handler:           mux,
        ReadHeaderTimeout: 5 * time.Second,
    }

    log.Println("GoTask API running at http://localhost:8080")

    if err := server.ListenAndServe(); err != nil &&
        err != http.ErrServerClosed {
        log.Fatal("server error:", err)
    }
}
```

### Understand the shared `writeJSON` function

Instead of repeating JSON response code in every handler, `writeJSON`
centralizes it.

- `w`: where the response is written.
- `status`: the HTTP status code to send.
- `data`: the Go value to encode.
- `any`: an alias for `interface{}`, meaning the function accepts a
  value of any type.

This is a small example of code reuse. Later, we will improve response
handling so encoding failures are handled before response headers are
committed.

### Important note about the server lifecycle

`ListenAndServe` blocks until the server stops or an error occurs. A
production service should implement graceful shutdown using
`server.Shutdown(ctx)` when it receives an operating-system termination
signal. We will cover that in the production-readiness module.

---

## 11. How to run and test the server

Start the application:

```powershell
go run .
```

Expected log:

```text
GoTask API running at http://localhost:8080
```

Open a second terminal to test it.

### Test the home route

```powershell
Invoke-WebRequest http://localhost:8080/
```

Expected body:

```text
Welcome to GoTask API!
```

### Test the health route

```powershell
Invoke-RestMethod http://localhost:8080/api/health
```

Expected JSON data:

```json
{
  "message": "Go backend is running successfully",
  "status": "healthy"
}
```

### Test the about route

```powershell
Invoke-RestMethod http://localhost:8080/api/about
```

Expected JSON data:

```json
{
  "name": "GoTask API",
  "language": "Go",
  "framework": "net/http",
  "version": "1.0.0"
}
```

### Test an unknown route

```powershell
Invoke-WebRequest http://localhost:8080/unknown
```

The server should return 404.

### Test with curl

If curl is available:

```powershell
curl.exe -i http://localhost:8080/api/health
```

The `-i` option displays response headers as well as the body.

---

## 12. Go concepts used in backend code

This section explains why the language features matter in real services.

### 12.1 Structs

**What:** A struct groups related fields into a type.

**Where to use:** - Request and response payloads. - Domain entities
such as `Task` and `User`. - Configuration. - Service dependencies.

```go
type Task struct {
    ID    int64  `json:"id"`
    Title string `json:"title"`
    Done  bool   `json:"done"`
}
```

### 12.2 Methods

**What:** A method is a function with a receiver.

```go
type TaskService struct{}

func (s *TaskService) ValidateTitle(title string) error {
    if title == "" {
        return fmt.Errorf("title is required")
    }
    return nil
}
```

**Where to use:** Attach behavior to a service, repository, or domain
type. Methods help organize code around the object responsible for the
behavior.

### 12.3 Interfaces

**What:** An interface describes a set of method behaviors.

```go
type TaskRepository interface {
    GetByID(id int64) (Task, error)
}
```

**Where to use:** Define what a service needs without forcing it to
depend on a specific database implementation. This makes testing and
swapping implementations easier.

Go types satisfy interfaces implicitly when they implement the required
methods.

### 12.4 Slices

**What:** A slice is a flexible view over an underlying array.

```go
tasks := []Task{}
tasks = append(tasks, Task{ID: 1, Title: "Learn Go"})
```

**Where to use:** Collections of records, query results, batches of
jobs, and lists of validation errors.

### 12.5 Maps

**What:** A map stores key-value pairs.

```go
headers := map[string]string{
    "Content-Type": "application/json",
}
```

**Where to use:** Lookup tables, in-memory indexes, grouped results, and
temporary data. Maps are not safe for concurrent read/write access
without synchronization.

### 12.6 Error handling

**What:** Functions often return an `error` as their last result.

```go
value, err := someOperation()
if err != nil {
    return err
}
```

**Where to use:** Database operations, file access, JSON decoding,
network calls, and business operations.

Handle errors at the right layer. Log internal details safely; return a
useful, non-sensitive message and suitable status to the client.

### 12.7 Context

**What:** `context.Context` carries request-scoped cancellation,
deadlines, and values across API boundaries.

**Where to use:** Database queries and outbound HTTP calls that should
stop when the client disconnects or a deadline expires.

```go
ctx := r.Context()
```

Do not store contexts in long-lived structs. Pass them explicitly to
operations that need them.

### 12.8 Goroutines and channels

**What:** A goroutine is a lightweight concurrent execution unit. A
channel communicates values between goroutines.

**Where to use:** - Concurrent independent API calls. - Background job
processing. - Bounded worker pools. - Streaming pipelines.

Do not start goroutines for every task without limits. Unbounded
concurrency can exhaust memory, database connections, or downstream
services.

### 12.9 Defer

**What:** `defer` schedules a function call to run when the surrounding
function returns.

```go
file, err := os.Open("data.txt")
if err != nil {
    return err
}
defer file.Close()
```

**Where to use:** Cleanup such as closing files, releasing locks, and
closing resources. Check errors from cleanup operations when they
matter.

### 12.10 Pointers

**What:** A pointer refers to a value's memory location.

**Where to use:** Modify a value through a function, avoid unnecessary
copies of large structs, and represent optional references where
appropriate.

Do not use pointers everywhere. Choose value or pointer semantics
deliberately.

---

## 13. Good practices and common mistakes

### Good practices

1.  Keep handlers focused on HTTP concerns: parse input, call
    application logic, and write a response.
2.  Validate every client-controlled input.
3.  Use explicit request and response structs.
4.  Set correct status codes and content types.
5.  Add timeouts to servers and outbound requests.
6.  Propagate `context.Context` to database and network operations.
7.  Use parameterized SQL queries; never concatenate user input into
    SQL.
8.  Keep secrets in environment variables or a secret manager, not in
    source control.
9.  Write tests for success paths and failure paths.
10. Run `gofmt`, `go vet`, and tests regularly.
11. Use structured logs in production.
12. Make authorization checks on the server, not only in the UI.

### Common mistakes

---

Mistake Better approach

---

One huge handler for every endpoint Separate handlers by responsibility

Returning 200 for errors Choose the correct HTTP status

Ignoring returned errors Handle or deliberately propagate
them

Trusting frontend validation Validate on the backend

Exposing password hashes in JSON Use dedicated response structs

Building SQL with string Use parameterized queries
concatenation

No server timeouts Configure appropriate timeouts

Unbounded goroutines Use bounded concurrency and
cancellation

Putting all code in `main.go` Introduce packages as the project
forever grows

Adding a framework before Learn `net/http` first
understanding HTTP

---

---

## 14. How the project will grow

Do not create every directory on day one. Start small, then introduce
structure when there is enough code to justify it.

### Stage 1: HTTP fundamentals

```text
go-task-api/
├── go.mod
└── main.go
```

Goal: understand server startup, routes, handlers, JSON, and status
codes.

### Stage 2: CRUD API

```text
go-task-api/
├── go.mod
├── main.go
├── task.go
└── handlers.go
```

Goal: create, list, retrieve, update, and delete tasks. At first, use an
in-memory slice to learn HTTP behavior. Remember that in-memory data
disappears when the server restarts.

### Stage 3: PostgreSQL

```text
go-task-api/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── task/
│   │   ├── handler.go
│   │   ├── service.go
│   │   └── repository.go
│   └── database/
│       └── postgres.go
├── migrations/
├── go.mod
└── go.sum
```

Goal: persist tasks in PostgreSQL and separate HTTP, business logic, and
data access.

### Stage 4: Production-oriented structure

```text
go-task-api/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── auth/
│   ├── config/
│   ├── middleware/
│   ├── task/
│   ├── user/
│   └── platform/
├── migrations/
├── api/
├── deployments/
├── Dockerfile
├── compose.yaml
├── go.mod
└── go.sum
```

The exact structure depends on the application. Avoid creating
abstractions and packages that do not solve a real problem.

### What are handler, service, and repository layers?

Layer Responsibility Example

---

Handler HTTP input/output Parse `POST /api/tasks`
Service Business rules Ensure task title is valid
Repository Data persistence Insert task into PostgreSQL

The request flow becomes:

```text
HTTP Request
    ↓
Handler
    ↓
Service
    ↓
Repository
    ↓
PostgreSQL
```

The response travels back through the layers.

---

## 15. PostgreSQL preview

PostgreSQL will become the persistent database for GoTask API.

A task table might look like:

```sql
CREATE TABLE tasks (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    is_completed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Why PostgreSQL?

- Relational data and strong consistency.
- Transactions for multi-step operations.
- Constraints to protect data integrity.
- Indexes to improve query performance.
- Mature tooling and production support.

### How Go will communicate with PostgreSQL

Later, we will use `pgx` or `database/sql` with an appropriate
PostgreSQL driver.

The usual flow:

1.  Load database configuration securely.
2.  Open a connection pool.
3.  Verify the connection during startup.
4.  Run schema migrations.
5.  Execute parameterized queries.
6.  Scan results into Go types.
7.  Handle errors and transaction boundaries.

Example of a parameterized query (illustrative; it assumes a database
connection named `db`):

```go
row := db.QueryRowContext(
    ctx,
    `SELECT id, title FROM tasks WHERE id = $1`,
    taskID,
)
```

`$1` is a parameter placeholder in PostgreSQL. The actual value is
passed separately, which helps prevent SQL injection.

Never build a query like:

```go
// Unsafe: do not do this with user-controlled input.
query := "SELECT * FROM tasks WHERE id = " + userInput
```

---

## 16. Learning roadmap

A suggested 14--16 week plan at roughly 1.5--2 hours of focused practice
per day:

Phase Topics Deliverable

---

1 Go language fundamentals CLI utilities
2 HTTP and `net/http` Health and about endpoints
3 REST and CRUD In-memory task API
4 PostgreSQL and SQL Persistent task API
5 Authentication and security Signup/login API
6 Architecture and testing Layered, tested API
7 Concurrency Worker pool
8 Redis and background jobs Cached task service
9 Docker and deployment Deployable Go service
10 gRPC and microservices Service-to-service communication

### Suggested study routine

- 20 minutes: read and understand one concept.
- 30 minutes: implement it without copying.
- 30 minutes: complete exercises and tests.
- 30 minutes: improve the GoTask API.
- 10 minutes: review and commit your code.

The schedule is a guide, not a deadline. Move forward when you can
explain and implement the current topic.

---

## 17. Exercises and review checklist

### Lesson 1 exercises

**Exercise 1 --- About endpoint**

Create:

```http
GET /api/about
```

Expected JSON:

```json
{
  "name": "GoTask API",
  "language": "Go",
  "framework": "net/http",
  "version": "1.0.0"
}
```

**Exercise 2 --- Info endpoint**

Create:

```http
GET /api/info
```

Return the application name, version, server status, and programming
language.

**Exercise 3 --- Request inspection**

Log the request method and path:

```go
log.Println("Method:", r.Method)
log.Println("Path:", r.URL.Path)
```

Call the endpoint and observe the terminal output.

**Exercise 4 --- JSON response helper**

Create a reusable `writeJSON` function that accepts a response writer,
status code, and arbitrary Go value.

**Exercise 5 --- Error route**

Try an unknown path and confirm that the server returns `404 Not Found`.

### Lesson 1 completion checklist

- [ ] Understand what a backend does.
- [ ] Understand client, server, request, and response.
- [ ] Explain HTTP methods and common status codes.
- [ ] Create a Go module.
- [ ] Start an HTTP server using `net/http`.
- [ ] Explain `http.ResponseWriter`.
- [ ] Explain `*http.Request`.
- [ ] Register routes with `http.NewServeMux`.
- [ ] Encode a Go struct as JSON.
- [ ] Test endpoints using PowerShell or curl.
- [ ] Complete the five exercises.

### Self-review questions

1.  What is the difference between a request and a response?
2.  What does `http.ListenAndServe` do?
3.  Why do handlers receive both `http.ResponseWriter` and
    `*http.Request`?
4.  What is a router responsible for?
5.  Why should an API return a suitable status code?
6.  What does a JSON struct tag do?
7.  Why should request input be validated?
8.  Why should a server have timeouts?
9.  Why should internal database errors not be sent directly to clients?
10. What is the difference between a handler, service, and repository?

Try to answer these without looking at the explanations.

---

## 18. Useful commands and resources

### Go commands

Command Purpose

---

`go version` Check installed Go version
`go run .` Run the current module
`go build ./...` Build packages
`go test ./...` Run tests
`go test -v ./...` Run tests with verbose output
`go test -race ./...` Detect many data races in tests
`go fmt ./...` Format Go source
`go vet ./...` Find suspicious code
`go mod tidy` Add missing and remove unused module requirements
`go get package@version` Add or update a dependency
`go doc net/http` Read package documentation

### Official learning resources

- [Go documentation](https://go.dev/doc/)
- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go standard library](https://pkg.go.dev/std)
- [Go HTTP package](https://pkg.go.dev/net/http)
- [Go JSON package](https://pkg.go.dev/encoding/json)
- [Go database documentation](https://go.dev/doc/database/)
- [PostgreSQL documentation](https://www.postgresql.org/docs/)
- [Go testing documentation](https://go.dev/doc/tutorial/add-a-test)

### Tools we will introduce later

- [PostgreSQL](https://www.postgresql.org/download/)
- [pgx](https://github.com/jackc/pgx)
- [sqlc](https://sqlc.dev/)
- [Docker](https://docs.docker.com/)
- [Redis](https://redis.io/docs/latest/)
- [Gin](https://gin-gonic.com/docs/)
- [Prometheus](https://prometheus.io/docs/introduction/overview/)
- [Grafana](https://grafana.com/docs/)

---

## Final learning principle

Do not try to memorize every Go package. Learn the concepts, understand
why a feature exists, know when to use it, and practice applying it in
your project.

For every new backend concept, ask:

1.  What problem does it solve?
2.  Where is it used in a real backend?
3.  How does Go implement it?
4.  What can go wrong?
5.  How do I test it?
6.  How does it fit into GoTask API?

**Current milestone:** Lesson 1 --- Native Go HTTP server.

**Next milestone:** Lesson 2 --- Build a RESTful Task API with GET,
POST, PUT, PATCH, DELETE, request validation, and consistent JSON
errors.

Happy coding! 🚀
