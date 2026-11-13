# Simple Makefile for a Go project

# Build the application
all: build test

build:
	@echo "Building..."
	
	
	@go build -o main cmd/api/main.go

# Run the application
run:
	@go run cmd/api/main.go

seed:
	@go run cmd/seed/main.go

# Create the next sequential Goose migration. Example: make migration name=add_order_notes
migration:
	@./scripts/create-migration.sh "$(name)"

# Create DB container
docker-run:
	@if docker compose -f docker-compose.yml -f docker-compose.local.yml up --build 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose -f docker-compose.yml -f docker-compose.local.yml up --build; \
	fi

# Shutdown DB container
docker-down:
	@if docker compose -f docker-compose.yml -f docker-compose.local.yml down 2>/dev/null; then \
		: ; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose -f docker-compose.yml -f docker-compose.local.yml down; \
	fi

# Run the Docker-free test suite
test:
	@echo "Running Docker-free tests..."
	@go test ./... -v

# Run PostgreSQL integration tests via Testcontainers (requires Docker)
itest:
	@echo "Running PostgreSQL integration tests with RUN_INTEGRATION=1..."
	@RUN_INTEGRATION=1 go test ./internal/database ./internal/customer ./internal/orders ./internal/server -count=1 -v

# Run the isolated real-API/PostgreSQL/browser commerce release gate.
commerce-e2e:
	@./scripts/commerce-e2e.sh

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -f main

# Live Reload
watch:
	@if command -v air > /dev/null; then \
            air; \
            echo "Watching...";\
        else \
            read -p "Go's 'air' is not installed on your machine. Do you want to install it? [Y/n] " choice; \
            if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
                go install github.com/air-verse/air@latest; \
                air; \
                echo "Watching...";\
            else \
                echo "You chose not to install air. Exiting..."; \
                exit 1; \
            fi; \
        fi

.PHONY: all build run seed migration test clean watch docker-run docker-down itest commerce-e2e
