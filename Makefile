APP=finance-tracker

.PHONY: run test build up down

run:
	go run ./cmd/server

test:
	go test ./...

build:
	go build -o bin/$(APP) ./cmd/server

up:
	docker compose up --build

down:
	docker compose down -v
