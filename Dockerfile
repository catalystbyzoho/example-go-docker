# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy source code
COPY main.go ./

# Build the application
# CGO_ENABLED=0 creates a statically linked binary
# GOOS=linux and GOARCH=amd64 ensure compatibility with linux/amd64 platform
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o go-docker-app .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS support (if needed in future)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/go-docker-app .

# Expose port 9000
EXPOSE 9000

# Run the application
CMD ["./go-docker-app"]

