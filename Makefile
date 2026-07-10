.PHONY: run build build-mcp build-all test test-cover lint migrate-hierarchy

include .env
export

run:
	go run ./cmd/starsbeyond

build:
	go build -o bin/starsbeyond ./cmd/starsbeyond

build-mcp:
	go build -o bin/mcp-agent ./cmd/mcp-agent
	go build -o bin/mcp-planner ./cmd/mcp-planner

build-all: build build-mcp

test:
	go test ./...

test-cover:
	go test -cover ./...

lint:
	golangci-lint run ./...

migrate-hierarchy:
	go run ./cmd/migrate-hierarchy -step=$(STEP)
