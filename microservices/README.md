# Microservices

Generated microservices layout with shared observability and shared libraries.

## Structure

- **observability/** – Shared observability stack (Tempo, Loki, Prometheus, Grafana, Promtail)
- **shared-libs/** – Shared libraries (middleware, telemetry, errors, types)
- **simple-service/** – This service (add more services by running mgen again with different specs)

## Quick Start

### 1. Start observability stack first (creates shared network)

```bash
cd observability
docker-compose -f docker-compose.observability.yml up -d
```

### 2. Start each service from its own directory

**Important:** Run each service from its own directory so that `./` mounts the correct code. Do not run multiple service compose files with `-f` from one directory (e.g. from `simple-service`), or the other service will get the wrong volume and won't work.

```bash
# Terminal 1 – simple-service
cd simple-service
# Create .env from env-template or copy .env.example
docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up -d

# Terminal 2 – simple-service2 (or another service)
cd simple-service2
docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up -d
```

Or run a service locally (with observability stack running):

```bash
cd simple-service   # or simple-service2
go mod tidy
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
go run cmd/server/main.go
```

### 3. Add another service

Generate a new service into this folder, then add it to observability/prometheus.yml scrape configs.

**MongoDB port:** If you run multiple services, each has its own MongoDB. Change the second service's MongoDB host port in its `docker-compose.yml` (e.g. `27018:27017`) so it doesn't conflict with the first service's `27017:27017`. The app still connects to `mongodb:27017` inside the container.

**📚 Detailed Guides:**
- [Adding a New Service](ADDING_NEW_SERVICE.md) - Complete guide for adding services
- [Extending Observability](EXTENDING_OBSERVABILITY.md) - Configure Promtail, Tempo, and Loki
