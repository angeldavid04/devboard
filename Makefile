# Variables
APP_NAME=devboard
MAIN_PATH=./cmd/api
MIGRATE_PATH=./migrations
DB_URL=postgresql://postgres:password@localhost:5432/devboard?sslmode=disable

.PHONY: run build test lint migrate-up migrate-down generate tidy help

## run: run the application
run:
	GO_ENV=development go run $(MAIN_PATH)/main.go

## build: build the binary
build:
	go build -o bin/$(APP_NAME) $(MAIN_PATH)

## test: run all tests with race detector
test:
	go test -race -cover ./...

## lint: analyze the code with golangci-lint
lint:
	golangci-lint run ./...

## migrate-up: apply all pending migrations
migrate-up:
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" up

## migrate-down: revert the last migration
migrate-down:
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" down 1

## generate: run go generate across the project
generate:
	go generate ./...

## tidy: clean and verify dependencies
tidy:
	go mod tidy
	go mod verify

## help: show this menu
help:
	@grep -E '^##' Makefile | sed 's/## //'

## docker-up: start the development services
docker-up:
	docker compose up -d

## docker-down: stop the development services
docker-down: 
	docker compose down

## docker-logs: view logs from all services
docker-logs:
	docker compose logs -f

## docs: generate OpenAPI documentation with swag
docs:
	swag init -g cmd/api/main.go -o docs