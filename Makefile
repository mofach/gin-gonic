.PHONY: run build test tidy up

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

up:
	docker compose up --build
