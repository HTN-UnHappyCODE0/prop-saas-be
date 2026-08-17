.PHONY: build run dev test clean sqlc migrate-up migrate-down docker-build docker-up docker-down docker-logs

APP_NAME=prop-saas-api
BUILD_DIR=bin

build:
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/api

run: build
	./$(BUILD_DIR)/$(APP_NAME)

dev:
	go run ./cmd/api

test:
	go test -v ./...

clean:
	rm -rf $(BUILD_DIR)

sqlc:
	sqlc generate

migrate-up:
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DATABASE_URL)" down

docker-build:
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f api
