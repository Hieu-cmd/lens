# Lens CLI - Development Commands

# Build the lens binary
build:
    go build -o lens ./cmd/lens

# Run tests
test:
    go test ./...

# Run linter
lint:
    golangci-lint run

# Tidy dependencies
tidy:
    go mod tidy

# Clean build artifacts
clean:
    rm -f lens

# Install to GOPATH/bin
install:
    go install ./cmd/lens

# Build and run with args
run *ARGS:
    go run ./cmd/lens {{ARGS}}

# Watch for changes and rebuild
watch:
    watchexec -e go -- just build

# Build with Nix
nix-build:
    nix build

# Enter dev shell
dev:
    nix develop
