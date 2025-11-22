.PHONY: help run build test migrate createdb dropdb clean install start-postgres

# Default target
help:
	@echo "╔════════════════════════════════════════════════════════════════╗"
	@echo "║                  Stocky - Makefile Commands                   ║"
	@echo "╚════════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "Available commands:"
	@echo ""
	@echo "  make run          - Run the application (auto-creates DB)"
	@echo "  make build        - Build the application binary"
	@echo "  make test         - Run all tests"
	@echo "  make migrate      - Run database migrations only"
	@echo "  make createdb     - Create the database manually"
	@echo "  make dropdb       - Drop the database (WARNING: deletes data)"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make install      - Install Go dependencies"
	@echo ""
	@echo "Quick Start:"
	@echo "  1. Ensure PostgreSQL is running"
	@echo "  2. Run: make run"
	@echo "  3. Visit: http://localhost:8080/health"
	@echo ""

# Run the application (auto-creates database if not exists)
run:
	@echo "╔════════════════════════════════════════════════════════════════╗"
	@echo "║                Starting Stocky Application...                 ║"
	@echo "╚════════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "📋 Pre-flight Checks:"
	@echo "   ✓ Loading environment variables from .env"
	@echo "   ✓ Checking PostgreSQL connection"
	@echo "   ✓ Auto-creating database if needed"
	@echo "   ✓ Running migrations"
	@echo ""
	@go run cmd/server/main.go

# Build the application
build:
	@echo "Building Stocky application..."
	@go build -o bin/stocky.exe cmd/server/main.go
	@echo "✅ Build complete: bin/stocky.exe"

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run migrations only (requires database to exist)
migrate:
	@echo "Running database migrations..."
	@go run cmd/server/main.go -migrate-only 2>&1 | grep -E "(migration|Database ready)"

# Create database manually
createdb:
	@echo "Creating database 'assignment'..."
	@psql -U postgres -c "CREATE DATABASE assignment;"
	@echo "✅ Database created successfully"

# Drop database (WARNING: deletes all data)
dropdb:
	@echo "⚠️  WARNING: This will delete all data!"
	@read -p "Are you sure? (yes/no): " confirm; \
	if [ "$$confirm" = "yes" ]; then \
		psql -U postgres -c "DROP DATABASE IF EXISTS assignment;"; \
		echo "✅ Database dropped"; \
	else \
		echo "❌ Operation cancelled"; \
	fi

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f bin/stocky.exe
	@echo "✅ Clean complete"

# Install dependencies
install:
	@echo "Installing Go dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies installed"

# Start PostgreSQL service (Windows)
start-postgres:
	@echo "Starting PostgreSQL service..."
	@net start postgresql-x64-16 || echo "PostgreSQL may already be running or requires admin privileges"
