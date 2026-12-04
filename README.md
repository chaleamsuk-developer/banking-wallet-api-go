# Banking Wallet API — Go Portfolio Project

A banking-inspired REST API demonstrating account management, deposits, withdrawals, transfers, transaction ledger entries, PostgreSQL transactions, and layered backend architecture.

**Stack:** Go, Gin, GORM, PostgreSQL, go-playground/validator, Zap, godotenv, google/uuid, testify, Docker Compose.

> Portfolio/learning project. This is not production banking software. Before real use, add authentication/authorization, idempotency keys, audit controls, rate limits, secrets management, reconciliation, security review, and operational monitoring.

## Features
- Create and retrieve wallet accounts
- Deposit and withdraw using integer minor currency units (`amount_cents`)
- Transfer between accounts with one database transaction
- Row-level locking (`SELECT ... FOR UPDATE`) to protect balance updates
- Paired ledger entries sharing a transaction reference UUID
- Transaction history with limit/offset pagination
- Request logging with structured Zap fields
- DTO validation and service-level business validation
- Unit tests for service behavior

## Requirements
- Go 1.23+
- Docker Desktop (for PostgreSQL)
- Postman or curl (optional)

## Run locally (Windows PowerShell)
```powershell
Copy-Item .env.example .env
docker compose up -d
go mod tidy
go run ./cmd/api
```
API: `http://localhost:8080`

Health check:
```powershell
Invoke-RestMethod http://localhost:8080/health
```

## API examples
Create two accounts:
```powershell
$alice = Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/accounts -ContentType "application/json" -Body '{"owner_name":"Alice","account_number":"100001"}'
$bob = Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/accounts -ContentType "application/json" -Body '{"owner_name":"Bob","account_number":"100002"}'
$alice.id
$bob.id
```
Deposit 100,000 cents:
```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/v1/accounts/$($alice.id)/deposit" -ContentType "application/json" -Body '{"amount_cents":100000}'
```
Withdraw 10,000 cents:
```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/v1/accounts/$($alice.id)/withdraw" -ContentType "application/json" -Body '{"amount_cents":10000}'
```
Transfer 25,000 cents:
```powershell
$body = @{from_account_id=$alice.id;to_account_id=$bob.id;amount_cents=25000} | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/transfers -ContentType "application/json" -Body $body
```
Get account and ledger:
```powershell
Invoke-RestMethod "http://localhost:8080/api/v1/accounts/$($alice.id)"
Invoke-RestMethod "http://localhost:8080/api/v1/accounts/$($alice.id)/transactions?limit=20&offset=0"
```

## Endpoints
| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/api/v1/accounts` | Create account |
| GET | `/api/v1/accounts/:id` | Account and balance |
| POST | `/api/v1/accounts/:id/deposit` | Deposit |
| POST | `/api/v1/accounts/:id/withdraw` | Withdraw |
| POST | `/api/v1/transfers` | Transfer |
| GET | `/api/v1/accounts/:id/transactions` | Paginated ledger |

## Architecture
```text
cmd/api/main.go
  ├── config + logger + database
  ├── Gin routes + middleware
  └── Handler -> Service -> Repository -> GORM -> PostgreSQL
```
- `cmd/api/main.go`: composition root, startup, dependency wiring, routes.
- `internal/config`: `.env` and environment configuration.
- `internal/database`: PostgreSQL connection.
- `internal/model`: GORM database models.
- `internal/dto`: API request structures.
- `internal/validation`: explicit validator instance and DTO validation.
- `internal/handler`: HTTP binding, response codes, request handling.
- `internal/service`: business rules and input validation.
- `internal/repository`: GORM queries and atomic database transactions.
- `internal/middleware`: structured HTTP request logs.
- `internal/logger`: development/production Zap logger configuration.

## Tests
```powershell
go test ./... -v
go test ./... -cover
```

## Important implementation notes
- Money is stored as `int64` minor units; never use floating-point values for money.
- Transfer runs in a single GORM transaction. Any failed write causes rollback.
- The source and destination account rows are locked in stable ID order to reduce deadlock risk.
- The service layer is tested with a fake repository; repository transaction behavior should additionally be integration-tested against PostgreSQL.

## API Documentation

Swagger UI is available at:

http://localhost:8080/swagger/index.html

Use Swagger UI to explore API endpoints,
request parameters, request bodies, and responses.