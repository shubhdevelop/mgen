# Quick Start Guide

This guide will help you generate your first microservice using mgen in under 5 minutes.

## Prerequisites

- Go 1.23 or later
- Docker and Docker Compose (for running infrastructure)
- MongoDB (can use Docker Compose setup provided)

## Step 1: Install Dependencies

```bash
cd /Users/shubham/Desktop/GO/mgen
go mod tidy
```

## Step 2: Build the Generator

```bash
make build
```

Or manually:

```bash
go build -o mgen cmd/mgen/main.go
```

## Step 3: Generate Your Service

```bash
./mgen -input examples/service.yaml -output ./my-service
```

This will generate a complete microservice in the `my-service` directory.

## Step 4: Set Up the Generated Service

```bash
cd my-service

# Initialize Go module
go mod init github.com/yourusername/my-service

# Download dependencies
go mod tidy
```

## Step 5: Start Infrastructure

From the `mgen/examples` directory:

```bash
cd ../examples
docker-compose up -d
```

This starts:
- MongoDB (port 27017)
- Tempo for tracing (port 4317)
- Loki for logs (port 3100)
- Prometheus for metrics (port 9090)
- Grafana for visualization (port 3000)

## Step 6: Configure Environment

```bash
cd ../my-service

# Create .env file
cat > .env << 'EOF'
DATABASE_URL=mongodb://admin:password@localhost:27017/user-service?authSource=admin
JWT_PUBLIC_KEY=test-public-key
SERVICE_AUTH_SECRET=test-secret-change-in-production
BILLING_SERVICE_BASE_URL=http://localhost:8081
PORT=8080
LOG_LEVEL=info
EOF

# Export environment variables
export $(cat .env | xargs)
```

## Step 7: Run the Service

```bash
go run cmd/server/main.go
```

You should see output like:

```
{"level":"info","ts":1234567890,"msg":"starting user-service","port":8080,"log_level":"info"}
{"level":"info","ts":1234567890,"msg":"connected to MongoDB"}
{"level":"info","ts":1234567890,"msg":"starting server","port":8080}
```

## Step 8: Test Your Service

### Health Check

```bash
curl http://localhost:8080/api/v1/health
```

Expected output: `OK`

### Metrics

```bash
curl http://localhost:8080/metrics
```

You'll see Prometheus metrics.

### Create a User (requires JWT token)

First, generate a test JWT token. For development, you can use a simple token:

```bash
# This is a test request - in production, use proper JWT tokens
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-jwt-token" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

## Step 9: View Observability Data

### Grafana Dashboard

1. Open http://localhost:3000 in your browser
2. Login (default: admin/admin)
3. Go to Explore
4. Select data source:
   - **Prometheus**: View metrics
   - **Loki**: View logs
   - **Tempo**: View traces

### Prometheus

1. Open http://localhost:9090
2. Query metrics like `http_requests_total`

## Understanding the Generated Code

### Project Structure

```
my-service/
├── cmd/server/main.go           # Entry point
├── internal/
│   ├── config/config.go         # Environment config
│   ├── types/types.go           # Request/response types
│   ├── errors/errors.go         # Error definitions
│   ├── middleware/              # Auth, logging, tracing
│   ├── telemetry/               # Observability
│   ├── repository/              # MongoDB data layer
│   ├── service/                 # Business logic
│   ├── handler/                 # HTTP handlers
│   ├── client/                  # External service clients
│   └── server/                  # Server setup
└── go.mod
```

### Key Components

1. **Config** (`internal/config/`): Loads environment variables
2. **Types** (`internal/types/`): Request/response models
3. **Middleware** (`internal/middleware/`):
   - JWT authentication
   - HMAC service-to-service auth
   - Rate limiting
   - Logging
   - Tracing
4. **Telemetry** (`internal/telemetry/`):
   - Zap logger
   - OpenTelemetry tracing
   - Prometheus metrics
5. **Repository** (`internal/repository/`): MongoDB data access
6. **Service** (`internal/service/`): Business logic
7. **Handler** (`internal/handler/`): HTTP request handling
8. **Client** (`internal/client/`): HTTP clients for external services
9. **Server** (`internal/server/`): Chi router and middleware setup

## Next Steps

### Customize Your Service

1. **Modify the YAML**: Edit `examples/service.yaml` to add/change:
   - Routes
   - Types
   - Authentication rules
   - Rate limits
   - External dependencies

2. **Regenerate**: Run `./mgen` again to update the service

3. **Implement Business Logic**: The generator creates stubs - fill in your business logic in:
   - `internal/service/service.go`
   - `internal/repository/repository.go`

### Add More Routes

```yaml
routes:
  - name: ListUsers
    method: GET
    path: /users
    auth:
      allow:
        public:
          required: true
          scopes: [admin]
    response:
      status: 200
      type: UserListResponse
```

### Add Database Operations

```yaml
repositories:
  UserRepository:
    methods:
      - name: List
        input: ListOptions
        output: UserList
      - name: Delete
        input: uuid
        output: void
```

### Add External Services

```yaml
dependencies:
  - service: notification-service
    client: http
    auth: service
    base_url_env: NOTIFICATION_SERVICE_URL
    methods:
      - name: SendEmail
        method: POST
        path: /emails
```

## Troubleshooting

### MongoDB Connection Issues

```bash
# Check if MongoDB is running
docker ps | grep mongo

# View MongoDB logs
docker logs mgen-mongodb
```

### Service Won't Start

```bash
# Check if port is already in use
lsof -i :8080

# View service logs
tail -f logs/service.log
```

### Tracing Not Working

```bash
# Check if Tempo is running
docker ps | grep tempo

# Verify OTLP endpoint
curl http://localhost:4317
```

## Production Checklist

- [ ] Use proper JWT keys (not test keys)
- [ ] Set strong HMAC secrets
- [ ] Configure proper MongoDB authentication
- [ ] Set up TLS/HTTPS
- [ ] Configure proper rate limits
- [ ] Set up monitoring alerts
- [ ] Enable log aggregation
- [ ] Configure backup strategies
- [ ] Set resource limits
- [ ] Use secrets management (Vault, etc.)

## Resources

- [Full Documentation](README.md)
- [Example Service](examples/service.yaml)
- [Chi Documentation](https://github.com/go-chi/chi)
- [MongoDB Go Driver](https://www.mongodb.com/docs/drivers/go/current/)
- [OpenTelemetry Go](https://opentelemetry.io/docs/instrumentation/go/)
- [Prometheus Go Client](https://prometheus.io/docs/guides/go-application/)
