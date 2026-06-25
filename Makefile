.PHONY: build run-server run-agent tidy migrate-up migrate-down seed lint

build:
	go build -o bin/vigil-server ./cmd/server
	go build -o bin/vigil-agent ./cmd/agent

run-server:
	go run ./cmd/server

run-agent:
	go run ./cmd/agent

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

migrate-up:
	migrate -path ./migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path ./migrations -database "$(DATABASE_URL)" down 1

seed:
	go run ./cmd/seed

test:
	go test ./... -v -race

.DEFAULT_GOAL := build
