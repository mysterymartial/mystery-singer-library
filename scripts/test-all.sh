#!/bin/bash

# Run all tests

echo "Running all tests..."

# Run unit tests
echo "Running unit tests..."
go test ./...

# Run integration tests
echo "Running integration tests..."
go test ./test/integration_test.go

# Run benchmark tests
echo "Running benchmark tests..."
go test -bench=. ./test/benchmark_test.go

# Run edge case tests
echo "Running edge case tests..."
go test ./test/edge_cases_test.go

echo "All tests complete!"










