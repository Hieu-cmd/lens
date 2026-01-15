default: build

# Build lens binary
build:
    go build -o lens ./cmd/lens

# Build with version info
build-release version commit:
    go build -ldflags "-s -w -X github.com/Hieu-cmd/lens/internal/adapter/cli.Version={{version}} -X github.com/Hieu-cmd/lens/internal/adapter/cli.Commit={{commit}}" -o lens ./cmd/lens

# Run lens with args
run *args:
    go run ./cmd/lens {{args}}

# Run tests
test:
    go test -v ./...

# Format code
fmt:
    go fmt ./...
    goimports -w .

# Lint code
lint:
    golangci-lint run

# Clean build artifacts
clean:
    rm -f lens

# Tidy dependencies
tidy:
    go mod tidy
