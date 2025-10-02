.PHONY: build test lint run clean

build:
	go build ./...

test:
	go test ./...

lint:
	golangci-lint run

run:
	go run ./cmd/syncage

clean:
	go clean ./...
