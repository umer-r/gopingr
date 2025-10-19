.PHONY: build run clean test lint

# Build the application
build:
	go build -o ./bin/goping cmd/goping/main.go

# Run the application with default config
run: build
	./goping -config configs/config.yaml

# Clean build artifacts
clean:
	rm -f goping

# Run tests
test:
	go test ./...

# Run linter
lint:
	golangci-lint run

# Install dependencies
deps:
	go mod tidy
	go mod download

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o ./bin/goping-linux-amd64 cmd/goping/main.go
	GOOS=darwin GOARCH=amd64 go build -o ./bin/goping-darwin-amd64 cmd/goping/main.go
	GOOS=windows GOARCH=amd64 go build -o ./bin/goping-windows-amd64.exe cmd/goping/main.go
