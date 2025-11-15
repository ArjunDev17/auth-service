# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app

# Install git for go modules if needed
RUN apk add --no-cache git

# Copy go.mod and go.sum and download modules
COPY go.mod ./
COPY go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /auth-service ./cmd/auth-serivce

# Final stage
FROM alpine:latest
WORKDIR /root/
# Copy binary
COPY --from=builder /auth-service .
# Expose port
EXPOSE 8080
# Run
CMD ["./auth-service"]
