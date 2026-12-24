
# Build stage
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Download dependencies first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy application source
COPY . .

# Build application
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -buildvcs=false \
    -ldflags="-s -w" \
    -o server .

# Runtime stage
FROM alpine:3.22

WORKDIR /app

# Runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy compiled binary
COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
