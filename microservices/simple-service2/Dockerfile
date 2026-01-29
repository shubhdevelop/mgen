############################
# Dev (hot reload) image
############################
FROM golang:1.25.5-alpine AS dev

WORKDIR /app

# Tools needed for 'go install' and module fetching.
RUN apk add --no-cache ca-certificates git

# Install hot-reload tool.
RUN go install github.com/air-verse/air@v1.61.5

EXPOSE 8081

# In dev we rely on bind-mounting the source (docker-compose) and 'air' will:
# - rebuild on changes
# - restart the binary
# Create tmp directory, download dependencies, do initial build, then start air
CMD sh -c "mkdir -p tmp && go mod download && go build -o ./tmp/simple-service2 ./cmd/server/main.go && air -c .air.toml"

############################`
# Build (production) image
############################
FROM golang:1.25.5-alpine AS builder

WORKDIR /app

# Install build dependencies in one layer
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files first for better layer caching
COPY go.mod go.sum* ./

# Download dependencies (cached layer if go.mod unchanged)
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build for production (no optimization flags - keeps debug info for troubleshooting)
RUN GOOS=linux GOARCH=amd64 go build \
    -o simple-service2 \
    ./cmd/server/main.go

############################
# Runtime (production)
############################
FROM alpine:3.20

# Install only ca-certificates for HTTPS and tzdata for timezone support
RUN apk --no-cache add ca-certificates tzdata && \
    update-ca-certificates && \
    rm -rf /var/cache/apk/*

WORKDIR /app

# Create non-root user for security
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

COPY --from=builder --chown=appuser:appuser /app/simple-service2 .

EXPOSE 8081

USER appuser

CMD ["./simple-service2"]
