# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install git and build tools if needed
RUN apk add --no-cache git

# Copy go.mod and go.sum (we skip go.sum since it's not generated locally)
COPY go.mod ./
# Generate go.sum inside the container and download dependencies
RUN go mod tidy

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0 is important because modernc.org/sqlite is a pure Go driver and does not require CGO.
# This makes cross-compilation and running in scratch/alpine containers much easier.
RUN CGO_ENABLED=0 GOOS=linux go build -o ticket-system .

# Run stage
FROM alpine:latest

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /app/ticket-system .

# Expose port 8080
EXPOSE 8080

# Run the executable
CMD ["./ticket-system"]
