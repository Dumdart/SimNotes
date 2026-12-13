.PHONY: run build test
run:
	go run ./cmd/api

dev:
	go run ./cmd/api -env dev

build:
	go build -o bin/simnote ./cmd/api

test:
	go test ./...
