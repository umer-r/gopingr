.PHONY: build run clean test lint

# Build the application
build:
	go build -o ./bin/gopingr ./cmd/gopingr/

# Run the application with default config
run: build
	./bin/gopingr $(filter-out $@,$(MAKECMDGOALS))

# Clean build artifacts
clean:
	rm -f ./bin/gopingr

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
	GOOS=linux GOARCH=amd64 go build -o ./bin/gopingr-linux-amd64 cmd/gopingr/main.go
	GOOS=darwin GOARCH=amd64 go build -o ./bin/gopingr-darwin-amd64 cmd/gopingr/main.go
	GOOS=windows GOARCH=amd64 go build -o ./bin/gopingr-windows-amd64.exe cmd/gopingr/main.go
