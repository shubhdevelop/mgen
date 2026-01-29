# Adding a New Service to the Microservices Scaffold

This guide walks you through adding a new service to your existing microservices setup while ensuring proper integration with the shared observability stack.

## Prerequisites

- Existing microservices scaffold created with `mgen`
- Observability stack running (Tempo, Loki, Prometheus, Grafana)
- `mgen` CLI tool installed

## Overview

When you add a new service to the microservices layout, you need to:

1. Generate the new service using `mgen`
2. Configure Prometheus to scrape metrics from the new service
3. (Optional) Update shared libraries if needed
4. Start the new service with observability integration

---

## Step 1: Generate the New Service

Navigate to your microservices root directory and run `mgen` with your new service specification:

```bash
cd /path/to/microservices

# Generate a new service
mgen generate \
  --layout microservices \
  --use-shared-libs \
  --shared-libs-module github.com/yourusername/microservices/shared-libs \
  path/to/new-service-spec.yaml
```

### Example Service Spec

Create a YAML specification file for your new service (e.g., `user-service.yaml`):

```yaml
service:
  name: user-service
  port: 8081
  description: User management service

runtime:
  go_version: "1.23"

endpoints:
  - path: /users
    method: POST
    description: Create a new user
    request_body:
      - name: email
        type: string
        required: true
      - name: name
        type: string
        required: true
    response:
      - name: id
        type: string
      - name: email
        type: string
      - name: name
        type: string
      - name: created_at
        type: time

  - path: /users/:id
    method: GET
    description: Get user by ID
    response:
      - name: id
        type: string
      - name: email
        type: string
      - name: name
        type: string
      - name: created_at
        type: time

env:
  - name: DATABASE_URL
    type: string
    sensitive: false
  - name: JWT_SECRET
    type: string
    sensitive: true
```

### What Gets Generated

The generator will create a new service directory with:

```
user-service/
├── .air.toml                    # Hot reload configuration
├── .dockerignore               # Docker ignore patterns
├── .env                        # Environment variables template
├── Dockerfile                  # Multi-stage Dockerfile (dev + prod)
├── docker-compose.yml          # Service-specific compose file
├── go.mod                      # Go module with shared-libs reference
├── cmd/
│   └── server/
│       └── main.go            # Service entry point
├── api/
│   └── routes.go              # HTTP routes
├── internal/
│   ├── config/
│   │   └── config.go          # Configuration loading
│   ├── handlers/
│   │   └── user_handler.go    # HTTP handlers
│   ├── services/
│   │   └── user_service.go    # Business logic
│   ├── repositories/
│   │   └── user_repository.go # Database operations
│   └── types/
│       └── user.go            # Domain types
```

---

## Step 2: Configure Prometheus Scraping

After generating the new service, you **must** add it to Prometheus scrape configuration so metrics are collected.

### Edit `observability/prometheus.yml`

Add a new scrape job for your service:

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  # Existing service
  - job_name: 'simple-service'
    static_configs:
      - targets: ['host.docker.internal:8080']
        labels:
          service: 'simple-service'
          environment: 'development'

  # NEW SERVICE - Add this block
  - job_name: 'user-service'
    static_configs:
      - targets: ['host.docker.internal:8081']  # Use the service port
        labels:
          service: 'user-service'
          environment: 'development'

  - job_name: 'prometheus'
    static_configs:
      - targets: ['localhost:9090']
```

> [!IMPORTANT]
> - Use `host.docker.internal:<PORT>` if running the service locally (outside Docker)
> - Use `<service-name>:<PORT>` if running the service in Docker with the same network
> - The port must match the port defined in your service spec

### Restart Prometheus

If Prometheus is already running, restart it to pick up the new configuration:

```bash
cd observability
docker-compose -f docker-compose.observability.yml restart prometheus
```

---

## Step 3: Configure the New Service

### Update Environment Variables

Navigate to your new service directory and configure the `.env` file:

```bash
cd user-service
cp .env .env.example  # Optional: create a template

# Edit .env with your actual values
nano .env
```

Key environment variables to configure:

```bash
# Database
DATABASE_URL=mongodb://admin:password@mongodb:27017

# Server
PORT=8081
LOG_LEVEL=info

# OpenTelemetry (for observability integration)
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
OTEL_SERVICE_NAME=user-service

# Service-specific variables
JWT_SECRET=your-secret-here-use-strong-random-string
```

> [!TIP]
> When running locally, use `http://localhost:4318` for OTLP endpoint.
> When running in Docker, use `http://tempo-distributor:4318`.

---

## Step 4: Start the New Service

You have two options for running your new service:

### Option A: Run Locally (Recommended for Development)

This approach gives you faster iteration and easier debugging:

```bash
cd user-service

# Install dependencies
go mod tidy

# Set OpenTelemetry endpoint for local development
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
export OTEL_SERVICE_NAME=user-service

# Run the service
go run cmd/server/main.go
```

The service will:
- Connect to MongoDB running in Docker (via `localhost:27017`)
- Send traces to Tempo (via `localhost:4318`)
- Expose metrics on `http://localhost:8081/metrics` for Prometheus

### Option B: Run in Docker with Hot Reload

This approach runs everything in containers:

```bash
cd user-service

# Start service with observability stack
docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up
```

The service will:
- Build using the `dev` target (includes hot reload with Air)
- Auto-reload on code changes
- Connect to the shared observability stack
- Use the same Docker network as other services

---

## Step 5: Verify Integration

### Check Service Health

```bash
# Health check endpoint
curl http://localhost:8081/health

# Expected response:
# {"status":"healthy"}
```

### Verify Observability Integration

1. **Prometheus Metrics**
   - Open: http://localhost:9090
   - Go to Status → Targets
   - Verify `user-service` target is UP
   - Query: `up{service="user-service"}`

2. **Grafana Dashboards**
   - Open: http://localhost:3000 (admin/admin)
   - Check that metrics from `user-service` are available
   - Create custom dashboards for your service

3. **Tempo Traces**
   - Open: http://localhost:3000
   - Go to Explore → Tempo
   - Search for traces with `service.name = user-service`

4. **Loki Logs**
   - Open: http://localhost:3000
   - Go to Explore → Loki
   - Query: `{container_name="mgen-user-service"}`

---

## Step 6: Update Shared Libraries (If Needed)

If your new service requires shared functionality:

### Add to Shared Libraries

```bash
cd shared-libs

# Add new middleware, types, or utilities
# Example: Add a new middleware
nano middleware/auth.go
```

### Update All Services

After modifying shared libraries, update all services that use them:

```bash
# In each service directory
cd simple-service
go get github.com/yourusername/microservices/shared-libs@latest
go mod tidy

cd ../user-service
go get github.com/yourusername/microservices/shared-libs@latest
go mod tidy
```

---

## Common Patterns

### Service-to-Service Communication

When services need to communicate:

```go
// In user-service, calling another service
import "net/http"

func (s *UserService) GetOrdersForUser(userID string) ([]Order, error) {
    // Use service name if in Docker network, or localhost if running locally
    orderServiceURL := os.Getenv("ORDER_SERVICE_URL") // http://order-service:8082
    
    resp, err := http.Get(fmt.Sprintf("%s/orders?user_id=%s", orderServiceURL, userID))
    // ... handle response
}
```

Add to `.env`:
```bash
ORDER_SERVICE_URL=http://localhost:8082  # For local development
# ORDER_SERVICE_URL=http://order-service:8082  # For Docker
```

### Shared Database vs Separate Databases

**Option 1: Shared MongoDB (Simpler)**
- All services use the same MongoDB instance
- Each service uses a different database name
- Configure in `.env`: `DATABASE_URL=mongodb://admin:password@mongodb:27017/user_db`

**Option 2: Separate MongoDB per Service (Better Isolation)**
- Add a new MongoDB service in `docker-compose.yml`
- Each service has its own database instance
- Better for production, more resource-intensive for development

---

## Troubleshooting

### Service Can't Connect to MongoDB

**Problem**: `connection refused` or `no such host`

**Solution**:
- If running locally: Use `localhost:27017`
- If running in Docker: Use `mongodb:27017`
- Ensure MongoDB is running: `docker ps | grep mongodb`

### Prometheus Not Scraping Metrics

**Problem**: Target shows as DOWN in Prometheus

**Solution**:
1. Check service is running: `curl http://localhost:8081/metrics`
2. Verify port in `prometheus.yml` matches service port
3. If running locally, ensure `host.docker.internal` is accessible
4. Restart Prometheus: `docker-compose -f docker-compose.observability.yml restart prometheus`

### No Traces in Tempo

**Problem**: Traces not appearing in Grafana

**Solution**:
1. Check OTLP endpoint: `echo $OTEL_EXPORTER_OTLP_ENDPOINT`
2. Verify Tempo is running: `docker ps | grep tempo`
3. Check service logs for telemetry errors
4. Ensure `OTEL_SERVICE_NAME` is set correctly

### Hot Reload Not Working

**Problem**: Code changes not triggering rebuild

**Solution**:
1. Check Air is running: Look for "watching..." in logs
2. Verify `.air.toml` configuration
3. Ensure source code is mounted: Check `volumes` in `docker-compose.yml`
4. Restart the container: `docker-compose restart user-service`

---

## Best Practices

### 1. Port Management

Assign unique ports to each service to avoid conflicts:

```
simple-service:  8080
user-service:    8081
order-service:   8082
payment-service: 8083
...
```

### 2. Environment Variables

- Always use `.env` files for local development
- Never commit `.env` files (add to `.gitignore`)
- Create `.env.example` as a template for other developers
- Use secrets management in production (e.g., Kubernetes Secrets, AWS Secrets Manager)

### 3. Service Naming

- Use kebab-case for service names: `user-service`, `order-service`
- Keep names descriptive but concise
- Match service name with directory name

### 4. Observability Labels

Add consistent labels to your services:

```yaml
# In prometheus.yml
labels:
  service: 'user-service'
  environment: 'development'
  team: 'platform'
  version: 'v1'
```

### 5. Health Checks

Ensure every service implements health check endpoints:

```go
// Already generated by mgen
router.GET("/health", func(c *gin.Context) {
    c.JSON(200, gin.H{"status": "healthy"})
})
```

### 6. Graceful Shutdown

Services should handle shutdown gracefully (already included in generated code):

```go
// Listen for interrupt signals
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

// Shutdown with timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := srv.Shutdown(ctx); err != nil {
    log.Fatal("Server forced to shutdown:", err)
}
```

---

## Quick Reference

### Starting Everything from Scratch

```bash
# 1. Start observability stack
cd observability
docker-compose -f docker-compose.observability.yml up -d

# 2. Start first service
cd ../simple-service
docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up -d

# 3. Start second service
cd ../user-service
docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up -d
```

### Stopping Everything

```bash
# Stop all services
cd simple-service
docker-compose down

cd ../user-service
docker-compose down

# Stop observability stack
cd ../observability
docker-compose -f docker-compose.observability.yml down
```

### Viewing Logs

```bash
# Service logs
docker logs -f mgen-user-service

# All logs for a service
cd user-service
docker-compose logs -f

# Observability stack logs
cd observability
docker-compose -f docker-compose.observability.yml logs -f
```

---

## Summary Checklist

When adding a new service, make sure you:

- [ ] Generate service using `mgen generate` with correct spec
- [ ] Add Prometheus scrape config in `observability/prometheus.yml`
- [ ] Restart Prometheus to pick up new config
- [ ] Configure `.env` file with correct values
- [ ] Set unique port for the service
- [ ] Start the service (locally or in Docker)
- [ ] Verify health endpoint responds
- [ ] Check Prometheus targets show service as UP
- [ ] Verify traces appear in Tempo
- [ ] Verify logs appear in Loki
- [ ] Update shared libraries if needed
- [ ] Document any service-specific setup requirements

---

## Additional Resources

- [Prometheus Configuration](https://prometheus.io/docs/prometheus/latest/configuration/configuration/)
- [Grafana Tempo Documentation](https://grafana.com/docs/tempo/latest/)
- [OpenTelemetry Go SDK](https://opentelemetry.io/docs/instrumentation/go/)
- [Gin Web Framework](https://gin-gonic.com/docs/)
- [MongoDB Go Driver](https://www.mongodb.com/docs/drivers/go/current/)

---

**Need Help?**

If you encounter issues not covered in this guide:
1. Check service logs: `docker logs mgen-<service-name>`
2. Check observability stack logs
3. Verify network connectivity between services
4. Review the generated code for any customization needs
