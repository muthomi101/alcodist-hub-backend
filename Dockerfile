# syntax=docker/dockerfile:1

# -----------------------------------------------------------
# Build stage
# -----------------------------------------------------------
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Install git (needed for go modules with private repos) and ca-certificates.
RUN apk add --no-cache git ca-certificates tzdata

# Copy go.mod and go.sum first to leverage Docker layer caching.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the code.
COPY . .

# Build a static, stripped binary (no CGO, smaller attack surface).
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o razorblog ./cmd/main.go

# -----------------------------------------------------------
# Final stage
# -----------------------------------------------------------
FROM alpine:3.24

WORKDIR /app

# Runtime dependencies: ca-certificates for TLS, tzdata for time zones.
RUN apk add --no-cache ca-certificates tzdata

# Create a non-root user for least-privilege execution.
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy the binary from builder.
COPY --from=builder /app/razorblog .

# Own the app dir by the non-root user.
RUN chown -R appuser:appgroup /app
USER appuser

# Expose port (match the Gin server).
EXPOSE 8080

# Health check: the /health endpoint reports server + MongoDB status.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

# Run the binary as non-root.
CMD ["./razorblog"]
