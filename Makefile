.PHONY: install dev build test docker-up docker-build

install:
	go mod tidy

dev:
	go run ./cmd/api

build:
	go build -o bin/server ./cmd/api

test:
	go test ./...

docker-up:
	docker compose up --build

docker-build:
	docker build -t fiber-go-microservice-boilerplate .
