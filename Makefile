.PHONY: build run dev test clean sqlc migrate-up migrate-down

APP_NAME=api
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
