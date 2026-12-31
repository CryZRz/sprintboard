# Load environment variables from .env if present
-include .env
export

# Variables
APP_NAME=sprintboard
MAIN_PATH=./cmd/api
MIGRATE_PATH=./migrations

.PHONY: run build test lint migrate-up migrate-down migrate-create generate tidy docker-up docker-down docker-logs docs help

## run: run the API server
run:
	go run $(MAIN_PATH)/main.go

## build: compile the binary
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

## test: run all tests with race detector and coverage
test:
	go test -race -cover ./...

## lint: analyze code with golangci-lint
lint:
	golangci-lint run ./...

## migrate-up: apply all pending database migrations
migrate-up:
	migrate -path $(MIGRATE_PATH) -database "$(DATABASE_URL)" up

## migrate-down: revert the last database migration
migrate-down:
	migrate -path $(MIGRATE_PATH) -database "$(DATABASE_URL)" down 1

## migrate-create: create a new migration (usage: make migrate-create name=create_users)
migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

## generate: run sqlc and go generate across the project
generate:
	sqlc generate
	go generate ./...

## tidy: clean up and verify Go modules
tidy:
	go mod tidy
	go mod verify

## docker-up: start development services (PostgreSQL & Redis)
docker-up:
	docker compose up -d

## docker-down: stop development services
docker-down:
	docker compose down

## docker-logs: stream logs from all Docker services
docker-logs:
	docker compose logs -f

## docs: generate OpenAPI documentation with Swagger
docs:
	swag init -g cmd/api/main.go -o docs

## help: show this help menu
help:
	@grep -E '^##' Makefile | sed 's/## //'
