.PHONY: run build test test-cover lint migrate

include .env
export

run:
	go run ./cmd/starsbeyond

build:
	go build -o bin/starsbeyond ./cmd/starsbeyond

test:
	go test ./...

test-cover:
	go test -cover ./...

lint:
	golangci-lint run ./...

migrate:
	go run ./cmd/starsbeyond -migrate-only
