APP_NAME=chainescrow-nexus
MAIN=./cmd/server

.PHONY: run build test fmt tidy docker-up docker-down

run:
	go run $(MAIN)

build:
	go build -o bin/$(APP_NAME) $(MAIN)

test:
	go test ./...

fmt:
	gofmt -w cmd internal

tidy:
	go mod tidy

docker-up:
	docker compose up --build

docker-down:
	docker compose down
