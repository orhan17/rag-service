.PHONY: run test lint

run:
	go run ./cmd/api

test:
	go test ./... -race

lint:
	golangci-lint run
