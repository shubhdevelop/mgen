.PHONY: build install test clean generate example

# Build the mgen binary
build:
	go build -o mgen cmd/mgen/main.go

# Install mgen to GOPATH/bin
install:
	go install cmd/mgen/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f mgen
	rm -rf generated/

# Generate example service
example: build
	./mgen -input examples/service.yaml -output generated/user-service

# Generate and run example
run-example: example
	cd generated/user-service && \
	go mod init github.com/acme/user-service && \
	go mod tidy && \
	echo "Service generated! Set environment variables and run:"
	echo "  cd generated/user-service"
	echo "  go run cmd/server/main.go"

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Update dependencies
deps:
	go mod tidy
	go mod download

# Help
help:
	@echo "Available targets:"
	@echo "  build        - Build the mgen binary"
	@echo "  install      - Install mgen to GOPATH/bin"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  example      - Generate example service"
	@echo "  run-example  - Generate and prepare example service"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code"
	@echo "  deps         - Update dependencies"
	@echo "  help         - Show this help message"
