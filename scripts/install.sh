#!/bin/bash

# Installation script for Pipeline Runner

set -e

echo "=========================================="
echo "  Pipeline Runner - Installation Script"
echo "=========================================="
echo ""

# Check for Go installation
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed."
    echo "Please install Go from https://golang.org/dl/"
    exit 1
fi

echo "✓ Go detected: $(go version)"
echo ""

# Download dependencies
echo "Downloading dependencies..."
go mod download
go mod tidy
echo "✓ Dependencies installed"
echo ""

# Build the binary
echo "Building pipeline binary..."
go build -o pipeline ./cmd/pipeline
echo "✓ Binary built: ./pipeline"
echo ""

# Optionally install to GOPATH
read -p "Install to \$GOPATH/bin? (y/n) " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    go install ./cmd/pipeline
    echo "✓ Installed to GOPATH/bin"
fi

echo ""
echo "=========================================="
echo "  Installation Complete!"
echo "=========================================="
echo ""
echo "Run the pipeline:"
echo "  ./pipeline --help"
echo ""
echo "Try an example:"
echo "  ./pipeline run examples/simple_dag.yaml"
echo ""
echo "Run tests:"
echo "  go test ./tests/..."
echo ""

