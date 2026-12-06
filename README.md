# Banking Wallet API

A RESTful banking wallet API built with Go (Golang), Gin, GORM, and PostgreSQL. This project demonstrates backend development concepts commonly used in financial applications, including account management, deposits, withdrawals, fund transfers, transaction history, and database transaction handling.

## Tech Stack

- **Language:** Go
- **Framework:** Gin
- **ORM:** GORM
- **Database:** PostgreSQL
- **Logging:** Uber Zap
- **Validation:** go-playground/validator
- **API Documentation:** Swagger
- **Containerization:** Docker & Docker Compose
- **Testing:** Go Testing, Testify

## Features

- Create and retrieve bank accounts
- Deposit and withdraw funds
- Transfer funds between accounts
- View account transaction history
- Validate request data
- Store transaction records in a ledger
- Use database transactions for fund transfers
- Handle concurrent transfers with row-level locking
- Structured application logging
- API documentation with Swagger

## Architecture

The project follows a layered architecture to separate responsibilities and improve maintainability.

```text
Client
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

## Project Structure

```text
.
├── cmd/
│   └── api/              # Application entry point
├── internal/
│   ├── config/           # Application configuration
│   ├── database/         # Database connection
│   ├── model/            # Database models
│   ├── dto/              # Request and response structures
│   ├── validation/       # Request validation
│   ├── handler/          # HTTP handlers
│   ├── service/          # Business logic
│   ├── repository/       # Database operations
│   ├── middleware/       # HTTP middleware
│   └── logger/           # Logging configuration
├── docs/                 # Swagger documentation
├── postman/              # Postman collection
├── .env                  # Local environment configuration
├── .env.example          # Environment configuration example
├── docker-compose.yml    # PostgreSQL container configuration
├── Dockerfile            # API Docker image configuration
├── go.mod                # Go module dependencies
└── README.md
```

## Requirements

- Go 1.25+
- Docker Desktop
- Git
- Postman (optional)
- DBeaver (optional, for database management)

## Getting Started

### 1. Start PostgreSQL

Make sure Docker Desktop is running, then execute:

```powershell
docker compose up -d
```

Check the container status:

```powershell
docker compose ps
```

PostgreSQL runs inside Docker and is exposed on port `5433`.

### 2. Run the Go API

Install dependencies:

```powershell
go mod download
```

Start the application:

```powershell
go run ./cmd/api
```

The API will be available at:

```text
http://localhost:8080
```

### 3. Health Check

```http
GET http://localhost:8080/health
```

## Database Connection

PostgreSQL connection details for local development:

| Setting | Value |
|---|---|
| Host | localhost |
| Port | 5433 |
| Database | 5433_db |
| Username | postgres |
| Password | postgres |

The Docker Compose configuration maps host port `5433` to PostgreSQL's container port `5432`.

The database data is stored in a Docker named volume, so it persists when the container is stopped or restarted.

### Database Management

You can use DBeaver to connect to PostgreSQL and inspect the database tables:

- `accounts`
- `ledger_entries`

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/api/v1/accounts` | Create an account |
| GET | `/api/v1/accounts/:id` | Get account details |
| POST | `/api/v1/accounts/:id/deposit` | Deposit funds |
| POST | `/api/v1/accounts/:id/withdraw` | Withdraw funds |
| POST | `/api/v1/transfers` | Transfer funds |
| GET | `/api/v1/accounts/:id/transactions` | Get transaction history |

## API Examples

### Create Account

```http
POST /api/v1/accounts
Content-Type: application/json
```

### Deposit Funds

```http
POST /api/v1/accounts/{id}/deposit
Content-Type: application/json
```

### Withdraw Funds

```http
POST /api/v1/accounts/{id}/withdraw
Content-Type: application/json
```

### Transfer Funds

```http
POST /api/v1/transfers
Content-Type: application/json
```

### Get Transaction History

```http
GET /api/v1/accounts/{id}/transactions
```

Refer to the Postman collection in the `postman/` directory for API request examples.

## Swagger API Documentation

When the API is running, access Swagger UI at:

```text
http://localhost:8080/swagger/index.html
```

## Testing

Run all tests:

```powershell
go test ./...
```

Run tests with coverage:

```powershell
go test ./... -cover
```

## Key Technical Implementations

- **Layered Architecture:** Separates HTTP handling, business logic, and database access.
- **GORM:** Handles database operations and model mapping.
- **Database Transactions:** Ensures fund transfers are processed consistently.
- **Row-Level Locking:** Uses PostgreSQL row locks to help prevent concurrent balance updates.
- **Ledger Entries:** Records financial transactions for deposits, withdrawals, and transfers.
- **Integer Amounts:** Stores monetary values as integer minor units (`amount_cents`) to avoid floating-point precision issues.
- **Input Validation:** Validates incoming API requests.
- **Structured Logging:** Uses Uber Zap for application logs.

## Limitations and Future Improvements

This project is intended for learning and portfolio demonstration. It is not production-ready banking software.

Potential improvements include:

- Authentication and authorization
- Role-based access control
- Idempotency keys
- Integration and end-to-end testing
- Database migration management
- Rate limiting
- Monitoring and observability

## Author

**GitHub:** [chaleamsuk-developer](https://github.com/chaleamsuk-developer)

**Project Repository:** [banking-wallet-api-go](https://github.com/chaleamsuk-developer/banking-wallet-api-go)