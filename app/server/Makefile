.PHONY: run build migrate test

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

migrate:
	./scripts/migrate.sh

test:
	go test ./...