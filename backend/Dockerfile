# Use official Golang image as base
FROM golang:1.23-alpine AS builder

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o cmd/api/main ./cmd/api/main.go

# Final stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates

# Create appuser to run the app as non-root
RUN adduser -D -s /bin/sh appuser

WORKDIR /app
COPY --from=builder /app/cmd/api/main ./main
COPY --from=builder /app/.env.example .env.example

# Allow app to bind to ports
EXPOSE 8080

# Run as non-root user
USER appuser

# Run the binary
CMD ["./main"]