# todo-app

A small REST API built with Go's standard library, following clean architecture.

Users can sign up, log in, and manage their own tasks.

## Stack

| Concern | Choice | Why |
| --- | --- | --- |
| HTTP | `net/http` | Go 1.22+ routing is enough; no framework needed |
| Logging | `log/slog` | structured logging in the standard library |
| Database | PostgreSQL + `pgx/v5` | no ORM — explicit SQL |
| Queries | `sqlc` | generates typed Go from `.sql` files |
| Migrations | `golang-migrate` | versioned, reversible schema changes |
| Validation | `go-playground/validator` | struct-tag based request validation |
| Auth | JWT + password hashing | stateless access tokens |

## Getting started

```bash
make help     # list available targets
make run      # start the server
make lint     # run golangci-lint
make test     # run tests with the race detector
```
