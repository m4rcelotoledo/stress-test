# Build stage
FROM golang:1.24-alpine AS builder

# Install necessary dependencies for compilation
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy dependencies files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Compile static binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o stress-test .

# Final stage
FROM scratch

# Copy CA certificates and timezone
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy compiled binary
COPY --from=builder /app/stress-test /stress-test

# Set entrypoint
ENTRYPOINT ["/stress-test"]
