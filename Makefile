.PHONY: dev test lint generate

dev:
	go run ./cmd/knowledge-api

test:
	go test ./...

lint:
	go test ./...

generate:
	echo "No generated assets yet"
