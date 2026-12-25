# Load .env if present and pass every variable to the commands below.
-include .env
export

# Variables
APP_NAME=todo-app
MAIN_PATH=./cmd/api

.PHONY: run build test lint tidy help docker-up docker-down docker-logs db-shell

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

## docker-up: start the development services in the background
docker-up:
	docker compose up -d

## docker-down: stop the development services
docker-down:
	docker compose down

## docker-logs: follow the logs of every service
docker-logs:
	docker compose logs -f

## db-shell: open a psql shell inside the database container
db-shell:
	docker compose exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

## help: show this menu
help:
	@grep -E '^##' Makefile | sed 's/## //'
