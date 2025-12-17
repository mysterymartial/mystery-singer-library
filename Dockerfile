# Multi-stage Dockerfile for CGO + TinyGo support
FROM golang:1.24-alpine AS builder

# Install build dependencies (including C compiler and libsodium for CGO)
RUN apk add --no-cache \
    gcc \
    musl-dev \
    git \
    make \
    pkg-config \
    libsodium-dev

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build Go binary with CGO (optimized C Ed25519 implementation)
WORKDIR /build
ENV CGO_ENABLED=1
RUN go build -ldflags="-w -s" -o signer ./cmd/server

# Final stage
FROM alpine:latest

RUN apk add --no-cache \
    ca-certificates \
    libc6-compat

WORKDIR /app

# Copy binary
COPY --from=builder /build/signer .

# Create directories
RUN mkdir -p /var/lib/signer/keystore /var/log/signer

# Set permissions
RUN chmod +x signer

EXPOSE 8080 9090

ENTRYPOINT ["./signer"]


