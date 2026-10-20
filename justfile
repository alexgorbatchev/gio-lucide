# Justfile for gio-lucide

default:
    @just --list

# Run unit tests across all packages
test:
    go test -v ./...

# Run static analysis
vet:
    go vet ./...

# Regenerate all 1,777 Lucide icons from upstream
generate:
    go run ./cmd/generate

# Download project dependencies for local development
setup:
    go mod download
