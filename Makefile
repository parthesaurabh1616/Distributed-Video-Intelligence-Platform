BINARY=processor

.PHONY: build up down logs lint test

build:
	go build -o $(BINARY) ./cmd/processor

up:
	docker compose up --build -d

down:
	docker compose down -v

logs:
	docker compose logs -f processor

lint:
	go vet ./...

test:
	go test -race ./...

tidy:
	go mod tidy
