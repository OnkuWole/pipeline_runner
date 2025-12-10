.PHONY: build test clean run-example install fmt vet lint

# Build the pipeline binary
build:
	go build -o pipeline ./cmd/pipeline

# Install the binary to $GOPATH/bin
install:
	go install ./cmd/pipeline

# Run tests
test:
	go test -v ./tests/...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./tests/...
	go tool cover -html=coverage.out -o coverage.html

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...

# Run a simple example
run-example: build
	./pipeline run examples/simple_dag.yaml

# Run the sample pipeline
run-sample: build
	./pipeline run examples/sample_dag.yaml

# Build and validate a DAG
validate: build
	./pipeline build examples/sample_dag.yaml

# Clean build artifacts
clean:
	rm -f pipeline
	rm -rf logs/
	rm -rf reports/
	rm -f coverage.out coverage.html

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run all checks
check: fmt vet test

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the pipeline binary"
	@echo "  install        - Install the pipeline binary to GOPATH/bin"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  fmt            - Format code"
	@echo "  vet            - Run go vet"
	@echo "  run-example    - Build and run simple example"
	@echo "  run-sample     - Build and run sample pipeline"
	@echo "  validate       - Validate a DAG"
	@echo "  clean          - Clean build artifacts and logs"
	@echo "  deps           - Download and tidy dependencies"
	@echo "  check          - Run fmt, vet, and tests"
	@echo "  help           - Show this help message"

