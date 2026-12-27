# Load .env if present and pass every variable to the commands below.
-include .env
export

# Variables
APP_NAME=todo-app
MAIN_PATH=./cmd/api
MIGRATE_PATH=./migrations

.PHONY: run build test lint tidy help docker-up docker-down docker-logs db-shell \
	migrate-create migrate-up migrate-down migrate-version generate \
	docker-app docker-migrate

## run: start the application
run:
	go run $(MAIN_PATH)

## build: compile the binary
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

## test: run all tests with the race detector
test:
	go test -race -cover ./...

## lint: analyze the code with golangci-lint
lint:
	golangci-lint run ./...

## tidy: clean up and verify dependencies
tidy:
	go mod tidy
	go mod verify

## docker-up: start the development services and wait until they are healthy
docker-up:
	docker compose up -d --wait

## docker-app: build and run everything in Docker, including the API
docker-app:
	docker compose --profile app up -d --build --wait

## docker-migrate: apply the migrations from a container, no local tools needed
docker-migrate:
	docker compose --profile tools run --rm migrate up

## docker-down: stop the development services
docker-down:
	docker compose --profile app --profile tools down

## docker-logs: follow the logs of every service
docker-logs:
	docker compose logs -f

## db-shell: open a psql shell inside the database container
db-shell:
	docker compose exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

## migrate-create: create a migration pair (usage: make migrate-create name=create_users)
migrate-create:
	migrate create -ext sql -dir $(MIGRATE_PATH) -seq $(name)

## migrate-up: apply every pending migration
migrate-up:
	migrate -path $(MIGRATE_PATH) -database "$(DATABASE_URL)" up

## migrate-down: revert the last migration
migrate-down:
	migrate -path $(MIGRATE_PATH) -database "$(DATABASE_URL)" down 1

## migrate-version: show the migration the database is currently on
migrate-version:
	migrate -path $(MIGRATE_PATH) -database "$(DATABASE_URL)" version

## generate: regenerate the sqlc code from the SQL queries
generate:
	sqlc generate

## help: show this menu
help:
	@grep -E '^##' Makefile | sed 's/## //'
