# Load .env if present and pass every variable to the commands below.
-include .env
export

# Variables
APP_NAME=todo-app
MAIN_PATH=./cmd/api

.PHONY: run build test lint tidy help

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

## help: show this menu
help:
	@grep -E '^##' Makefile | sed 's/## //'
