# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A RESTful product management API built with Go + Gin, using MySQL 8 and Redis 7. Follows Clean Architecture (Hexagonal/Ports & Adapters) with Google Wire for dependency injection.

## Commands

```bash
# Development
make setup          # Install mockgen, generate mocks, run wire
make up             # docker compose up --build
make down           # docker compose down
make restart        # Restart backend container
make logs           # Tail backend logs

# Database
make migrate-up     # Run pending migrations
make migrate-down   # Rollback last migration
make migrate-create # Create new migration file (interactive)
make seed           # Seed database

# Code generation (run after changing interfaces or DI bindings)
make wire           # Regenerate wire_gen.go
make mock           # Regenerate mocks for productdatacreate outport

# Testing
make test           # Run all unit tests
make test-cover     # Generate HTML coverage report
```

Run locally without Docker: `go run main.go` (requires MySQL at 127.0.0.1:8889 and Redis at 127.0.0.1:6379 per `config.toml`).

## Architecture

### Layer Breakdown

```
HTTP Request
  → controller/handler/     (Gin handlers, request binding, response formatting)
  → usecase/<name>/         (Business logic — Inport interface defines the contract)
  → domain/gateway/         (Implements all Outports: MySQL queries + Redis caching)
  → MySQL / Redis
```

Each use case directory (e.g., `usecase/productdatacreate/`) contains:
- `inport.go` — input interface the handler calls
- `outport.go` — output interface the gateway implements
- `interactor.go` — business logic implementation
- `interactor_test.go` — unit tests using generated mocks

### Dependency Injection

Google Wire wires everything together. After adding a new use case or changing interfaces:
1. Update `app/wire.go` with the new provider
2. Run `make wire` to regenerate `app/wire_gen.go`

Never edit `wire_gen.go` manually.

### Caching Strategy

`domain/gateway/gateway.go` holds both a `*sql.DB` and `redis.Client`. Cache-through pattern:
- On read: check Redis → miss → query MySQL → write to Redis
- On write/delete: invalidate Redis by key pattern (`redisttl.go` defines patterns)
- TTLs configured in `config.toml` (product detail: 5m, list: 2m, type detail: 1h, type list: 30m)

### API Routes

Base: `/api/v1`

| Method | Path | Auth Required |
|--------|------|--------------|
| POST | `/authx/login` | No |
| POST | `/authx/register` | No |
| POST/GET/PUT/DELETE | `/products`, `/products/:id` | JWT Bearer |
| POST/GET/PUT/DELETE | `/type-products`, `/type-products/:id` | JWT Bearer |

JWT middleware lives in `middleware/auth.go`. Trace ID middleware in `middleware/traceid.go`.

### Adding a New Use Case

1. Create `usecase/<name>/` with `inport.go`, `outport.go`, `interactor.go`
2. Add gateway method(s) implementing the new Outport in `domain/gateway/`
3. Add handler in `controller/handler/`
4. Register route in `controller/handler/app_router.go`
5. Update `app/wire.go` and run `make wire`
6. Generate mocks with `make mock` (update the mock target in Makefile if needed)

### Configuration

`config.toml` — all app config (server port, DB DSN, Redis addr, JWT secret, cache TTLs). Loaded via Viper (`config/viper.go`).

### Error Handling

Custom domain errors in `domain/domerror/`. HTTP response helpers in `helpers/http.go`. Validation uses `go-playground/validator` with messages in Indonesian locale.
