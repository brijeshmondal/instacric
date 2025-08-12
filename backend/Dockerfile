# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install git for go mod download
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy all source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o bin/instacric-backend \
    cmd/main.go

# Final stage
FROM alpine:latest

# Install necessary packages
RUN apk --no-cache add ca-certificates tzdata wget curl

# Create non-root user
RUN adduser -D -s /bin/sh appuser

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/bin/instacric-backend .

# Create necessary directories with proper permissions
RUN mkdir -p data/cache && \
    mkdir -p credentials && \
    chown -R appuser:appuser data/ && \
    chown -R appuser:appuser credentials/

# Change ownership to non-root user
RUN chown appuser:appuser instacric-backend

# Switch to non-root user
USER appuser

# Environment variables with defaults
ENV PORT=8080
ENV GCS_BUCKET_NAME=""
ENV GOOGLE_APPLICATION_CREDENTIALS=""
ENV API_BASE_URL="https://cricbuzz-cricket.p.rapidapi.com"
ENV API_KEY=""

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=30s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:${PORT}/health || exit 1

# Run the application
CMD ["./instacric-backend"]
