.PHONY: help build run test clean docker-up docker-down fmt lint config

help:
	@echo "SudoSecure Backend - Development Commands"
	@echo ""
	@echo "  make config         Create config.yaml from config.example.yaml"
	@echo "  make build          Build the Go application"
	@echo "  make run            Run the server locally"
	@echo "  make test           Run tests"
	@echo "  make clean          Clean build artifacts"
	@echo "  make fmt            Format code"
	@echo "  make lint           Lint code (requires golangci-lint)"
	@echo "  make docker-up      Start Docker Compose stack"
	@echo "  make docker-down    Stop Docker Compose stack"
	@echo "  make migrate        Run database migrations"

config:
	@if [ ! -f config.yaml ]; then \
		cp config.example.yaml config.yaml; \
		echo "✓ Created config.yaml from config.example.yaml"; \
		echo "  IMPORTANT: Edit config.yaml and change jwt_secret!"; \
	else \
		echo "config.yaml already exists"; \
	fi

build: config
	go build -o server ./cmd/server

run: build
	./server -config config.yaml

test:
	go test -v ./...

clean:
	rm -f server
	rm -rf data/

fmt:
	go fmt ./...

lint:
	golangci-lint run

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f backend

migrate:
	@echo "Migrations are automatically applied on first startup"
	@echo "Or run: mysql -u root -p < migrations/001_init_schema.sql"

.DEFAULT_GOAL := help
