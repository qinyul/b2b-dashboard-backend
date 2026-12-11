# B2B Dashboard Backend (Cash-Flow Engine)

A Go backend API for the B2B Cash-Flow Engine dashboard, built with the Go standard library (`net/http`), PostgreSQL (`pgx/v5`), Supabase Auth (JWT/JWKS), and designed to run both as a local HTTP server with graceful shutdown and as Vercel serverless functions.

## Tech Stack

* **Language:** Go 1.26 (`net/http`)
* **Database:** PostgreSQL via `pgx/v5` (`pgxpool`, serverless-optimized connection pooling)
* **Authentication:** Supabase Auth & JWT verification via JWKS (`golang-jwt/jwt/v5`, `keyfunc/v3`)
* **Validation:** `go-playground/validator/v10`
* **Testing:** `testify`, `testcontainers-go` (PostgreSQL integration tests)
* **Deployment:** Local binary or Vercel Serverless Functions (`vercel.json`)

## Project Structure

```text
b2b-dashboard-backend/
├── api/                     # HTTP handlers (also Vercel serverless entrypoints)
│   ├── auth/                # Login & registration handlers + tests
│   ├── categories.go        # Category CRUD endpoints + tests
│   ├── profile.go           # User profile endpoints + tests
│   └── transactions.go      # Transaction endpoints + tests
├── internal/
│   ├── domain/              # Domain models (auth, category, profile, transaction)
│   ├── repository/          # PostgreSQL data-access layer
│   └── service/             # Business logic layer + unit tests
├── pkg/
│   ├── db/                  # Singleton pgxpool connection manager
│   ├── logger/              # Structured logging
│   ├── middleware/          # Auth (JWKS), logging, request tracing, middleware chaining
│   ├── response/            # Standardized JSON response helpers
│   └── validator/           # Request struct validation
├── main.go                  # Local HTTP server with graceful shutdown
├── Makefile                 # Run, build, and test shortcuts
└── vercel.json              # Vercel CORS & serverless configuration
```

## API Endpoints

| Endpoint | Description |
| :--- | :--- |
| `/api/auth/register` | Register a new user via Supabase Auth |
| `/api/auth/login` | Authenticate user and retrieve access token |
| `/api/profile` | Manage authenticated user profile |
| `/api/categories` | Manage cash-flow categories |
| `/api/transactions` | Manage cash-flow transactions |

Protected routes require a valid Supabase JWT bearer token verified against `SUPABASE_JWKS_URL`.

## Environment Variables

Create a `.env` file in the root of `b2b-dashboard-backend/` (loaded automatically via `godotenv`):

```env
DATABASE_URL=postgres://user:password@localhost:5432/cashflow?sslmode=disable
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=your-supabase-anon-key
SUPABASE_JWKS_URL=https://your-project.supabase.co/auth/v1/.well-known/jwks.json
PORT=8080
```

## Getting Started

### Prerequisites

* Go 1.26+
* PostgreSQL database (or Supabase PostgreSQL)
* Docker / Colima (required for running `testcontainers-go` integration tests)

### Run Locally

```bash
make run
# or
go run main.go
```

The server starts on `http://localhost:8080` (or `PORT` if configured) and supports graceful shutdown on `SIGINT`/`SIGTERM`.

### Build

```bash
make build
```

This compiles the binary to `bin/server`.

### Run Tests

```bash
# Run all unit and integration tests
make test

# Run only API integration tests (uses Testcontainers PostgreSQL)
make test-api
```

> **Note for macOS / Colima users:** The `Makefile` pre-configures `DOCKER_HOST` and `TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE` for Colima. If you use Docker Desktop, you can run `go test -v ./...` directly.
