.PHONY: dev build run templ db db-stop db-migrate clean

# Development with live reload
dev: templ
	go run ./cmd/server/main.go

# Build binary
build: templ
	go build -o bin/streamwait ./cmd/server/main.go

# Run built binary
run: build
	./bin/streamwait

# Generate templ files
templ:
	templ generate

# Start PostgreSQL
db:
	docker compose up -d postgres

# Stop PostgreSQL
db-stop:
	docker compose down

# Run migrations manually
db-migrate:
	docker compose exec postgres psql -U streamwait -d streamwait -f /docker-entrypoint-initdb.d/001_init.sql

# Install dependencies
deps:
	go mod tidy
	go install github.com/a-h/templ/cmd/templ@latest

# Clean build artifacts
clean:
	rm -rf bin/ tmp/
	find . -name "*_templ.go" -delete
