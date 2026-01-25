FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy plate-auth module first
COPY plate-auth/ ./plate-auth/

# Copy workloads go mod files
COPY workloads/go.mod workloads/go.sum ./workloads/
WORKDIR /app/workloads
RUN go mod download

# Copy workloads source code
COPY workloads/ .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o workloads .

# Final stage
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates for HTTPS calls
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/workloads/workloads .
COPY --from=builder /app/workloads/config.yaml .

# Expose port
EXPOSE 8080

# Run the service
CMD ["./workloads", "serve"]
