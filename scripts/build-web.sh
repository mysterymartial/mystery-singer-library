#!/bin/bash

# Build web server

echo "Building web server..."

# Build Go binary
go build -o signer ./cmd/server

echo "Build complete!"
echo "Run with: ./signer"










