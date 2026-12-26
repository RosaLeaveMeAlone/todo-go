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

## Prerequisites

Go and Docker:

- Go 1.27.5 or newer (the version declared in `go.mod`)
- Docker with Compose v2

Two CLI tools. They are binaries, not Go dependencies, so they do not appear in
`go.mod` and every contributor installs them once:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

`go install` drops the binaries in `$(go env GOPATH)/bin`. Make sure that
directory is on your `PATH`:

```bash
echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.bashrc && source ~/.bashrc
```

Check they are reachable:

```bash
migrate -version
sqlc version
```

## Getting started

```bash
cp .env.example .env     # adjust if the defaults clash with something local
make docker-up           # start Postgres
make migrate-up          # create the schema
make run                 # start the API on http://localhost:8080
```

Verify it is alive:

```bash
curl localhost:8080/health
# {"status":"ok"}
```

The `JWT_SECRET` in `.env.example` is a placeholder that only exists so the
server starts. Generate a real one before using this anywhere else — the
application refuses to start on anything shorter than 32 bytes:

```bash
openssl rand -base64 48
```

## API

| Method | Path | Auth | |
| --- | --- | --- | --- |
| GET | `/health` | — | liveness check |
| POST | `/api/v1/auth/register` | — | create an account |
| POST | `/api/v1/auth/login` | — | exchange credentials for an access token |
| GET | `/api/v1/auth/me` | Bearer | the account behind the token |
| POST | `/api/v1/auth/forgot-password` | — | issue a single-use reset token |
| POST | `/api/v1/auth/reset-password` | — | spend a token and set a new password |

There is no mail adapter yet, so `forgot-password` does not send anything: the
token is printed by the running server and meant to be copied from there.

```json
{"level":"WARN","msg":"password reset token issued (development notifier)",
 "email":"joel@example.com","token":"FFRF3efNnkHv5_VY4gXdbMXI_LtVpCk_phKlcpjTdXY"}
```

Both `forgot-password` and `login` answer the same way whether or not the email
is registered. That is deliberate: a different answer would turn either endpoint
into a way of discovering which addresses have accounts.

## Make targets

```bash
make help     # list every target
make run      # start the application
make build    # compile the binary into bin/
make test     # run tests with the race detector
make lint     # run golangci-lint

make docker-up    # start the development services
make docker-down  # stop them (data survives; `docker compose down -v` deletes it)
make docker-logs  # follow the logs
make db-shell     # open a psql shell in the database container

make migrate-create name=create_users  # create a migration pair
make migrate-up                        # apply pending migrations
make migrate-down                      # revert the last one
make migrate-version                   # show the current schema version

make generate # regenerate the sqlc code after changing a .sql file
```

## Configuration

Every value comes from the environment. `make` loads `.env` for local
development; in production the orchestrator injects the variables instead — the
application only ever calls `os.Getenv`, it never reads a file.

See `.env.example` for the full list.
