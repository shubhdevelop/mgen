# Extending Observability Stack for New Services

This guide explains how to configure **Promtail**, **Tempo**, and **Loki** when adding new services to your microservices architecture. The observability stack is designed to automatically collect logs and traces from all services with minimal configuration.

## Table of Contents

- [Overview](#overview)
- [Promtail Configuration](#promtail-configuration)
- [Tempo Configuration](#tempo-configuration)
- [Loki Configuration](#loki-configuration)
- [Complete Example](#complete-example)
- [Advanced Configurations](#advanced-configurations)
- [Troubleshooting](#troubleshooting)

---

## Overview

### What Each Component Does

| Component | Purpose | Auto-Discovery |
|-----------|---------|----------------|
| **Promtail** | Collects logs from services and sends to Loki | ✅ Yes (Docker containers) |
| **Loki** | Stores and indexes logs for querying | ✅ Yes (no config needed) |
| **Tempo** | Stores and queries distributed traces | ✅ Yes (OTLP endpoint) |

> [!IMPORTANT]
> **Good News**: Promtail, Tempo, and Loki are configured to **automatically discover** new services with minimal or no configuration changes required!

### When Configuration is Needed

| Scenario | Promtail | Tempo | Loki |
|----------|----------|-------|------|
| Service running in Docker | ❌ No config needed | ❌ No config needed | ❌ No config needed |
| Service running on host (local dev) | ⚠️ Optional (for file logs) | ❌ No config needed | ❌ No config needed |
| Custom log format | ✅ Yes | ❌ No | ❌ No |
| Custom labels/filtering | ✅ Yes | ⚠️ Optional | ❌ No |
| Multi-tenancy | ✅ Yes | ✅ Yes | ✅ Yes |

---

## Promtail Configuration

Promtail is configured in [`observability/promtail-config.yml`](file:///Users/shubham/Desktop/GO/mgen/microservices/observability/promtail-config.yml).

### Current Configuration

The current setup has **two scrape jobs**:

1. **`simple-service-host`** - Collects logs from host machine files
2. **`docker-containers`** - Auto-discovers and collects logs from all Docker containers

### Automatic Docker Container Discovery

**No configuration needed!** Promtail automatically discovers all Docker containers using Docker service discovery:

```yaml
scrape_configs:
  # Scrape logs from Docker containers
  - job_name: docker-containers
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
        refresh_interval: 5s
```

This configuration:
- ✅ Automatically detects **all** Docker containers
- ✅ Extracts container name, compose service, and project labels
- ✅ Parses JSON logs automatically
- ✅ Works for any new service you add

### Adding a New Service (Host-based Logs)

If your service runs on the **host machine** and writes logs to files, add a new scrape config:

```yaml
scrape_configs:
  # Existing config...
  
  # NEW: Add this for user-service running on host
  - job_name: user-service-host
    static_configs:
      - targets:
          - localhost
        labels:
          job: user-service
          service: user-service
          environment: development
          __path__: /var/log/user-service/*.log
    pipeline_stages:
      - json:
          expressions:
            level: level
            msg: msg
            caller: caller
            ts: ts
            method: method
            path: path
            status: status
      - labels:
          level:
      - timestamp:
          source: ts
          format: Unix
```

### Custom Log Parsing

If your service uses a **custom log format**, modify the `pipeline_stages`:

#### Example: Plain Text Logs

```yaml
- job_name: legacy-service
  static_configs:
    - targets:
        - localhost
      labels:
        job: legacy-service
        service: legacy-service
        __path__: /var/log/legacy/*.log
  pipeline_stages:
    # Parse plain text logs with regex
    - regex:
        expression: '^(?P<timestamp>\S+) (?P<level>\S+) (?P<message>.*)$'
    - labels:
        level:
    - timestamp:
        source: timestamp
        format: RFC3339
```

#### Example: Logfmt Format

```yaml
pipeline_stages:
  - logfmt:
      mapping:
        level: level
        msg: msg
        service: service
  - labels:
      level:
      service:
```

### Adding Custom Labels

Add labels to help filter and organize logs:

```yaml
- job_name: payment-service
  static_configs:
    - targets:
        - localhost
      labels:
        job: payment-service
        service: payment-service
        team: payments           # Custom label
        criticality: high        # Custom label
        region: us-east-1        # Custom label
        __path__: /var/log/payment-service/*.log
```

### Filtering Logs

Exclude certain log levels or patterns:

```yaml
pipeline_stages:
  - json:
      expressions:
        level: level
        msg: msg
  
  # Drop debug logs in production
  - match:
      selector: '{level="debug"}'
      action: drop
  
  # Only keep errors and warnings
  - match:
      selector: '{level!~"error|warn"}'
      action: drop
```

### Applying Changes

After modifying `promtail-config.yml`:

```bash
cd observability
docker-compose -f docker-compose.observability.yml restart promtail

# Verify Promtail is running
docker logs mgen-promtail

# Check Promtail targets
curl http://localhost:9080/targets
```

---

## Tempo Configuration

Tempo is configured in [`observability/tempo.yaml`](file:///Users/shubham/Desktop/GO/mgen/microservices/observability/tempo.yaml).

### Automatic Trace Collection

**No configuration needed for new services!** Tempo accepts traces via OTLP (OpenTelemetry Protocol):

- **gRPC endpoint**: `http://tempo-distributor:4317`
- **HTTP endpoint**: `http://tempo-distributor:4318`

All services generated by `mgen` automatically send traces to Tempo using the `OTEL_EXPORTER_OTLP_ENDPOINT` environment variable.

### Current Configuration Highlights

```yaml
distributor:
  receivers:
    otlp:
      protocols:
        grpc:
          endpoint: 0.0.0.0:4317  # Accepts traces from all services
        http:
          endpoint: 0.0.0.0:4318  # Accepts traces from all services
```

### When to Modify Tempo Configuration

You typically **don't need to modify** Tempo configuration for new services. However, you may want to customize:

#### 1. Adding Service-Specific Labels

Add global labels to all traces:

```yaml
distributor:
  receivers:
    otlp:
      protocols:
        http:
          endpoint: 0.0.0.0:4318
  # Add global attributes to all spans
  span_name_as_resource_attribute: true
  
overrides:
  defaults:
    # Add custom attributes
    global_tags:
      cluster: production
      region: us-east-1
```

#### 2. Adjusting Retention and Storage

Control how long traces are stored:

```yaml
storage:
  trace:
    backend: local
    local:
      path: /tmp/tempo/blocks
    wal:
      path: /tmp/tempo/wal
    pool:
      max_workers: 100
      queue_depth: 10000
    # Add retention policy
    block:
      retention: 168h  # Keep traces for 7 days
```

#### 3. Sampling Configuration

Control which traces are stored (useful for high-traffic services):

```yaml
overrides:
  defaults:
    # Sample 50% of traces
    ingestion_rate_limit_bytes: 5000000
    ingestion_burst_size_bytes: 10000000
    
    # Per-service sampling
    per_tenant_override_config: |
      overrides:
        user-service:
          ingestion_rate_limit_bytes: 10000000  # Higher limit for important service
        batch-processor:
          ingestion_rate_limit_bytes: 1000000   # Lower limit for background jobs
```

#### 4. Metrics Generation

Tempo can generate metrics from traces (already enabled):

```yaml
metrics_generator:
  registry:
    external_labels:
      source: tempo
      cluster: docker-compose
      # Add custom labels
      environment: development
      team: platform
  storage:
    path: /tmp/tempo/generator/wal
    remote_write:
      - url: http://prometheus:9090/api/v1/write
        send_exemplars: true
        # Add custom headers for authentication
        headers:
          X-Scope-OrgID: tenant-1
```

### Service-Specific Trace Configuration

Configure tracing behavior **in your service code** or environment variables:

```bash
# In service .env file
OTEL_EXPORTER_OTLP_ENDPOINT=http://tempo-distributor:4318
OTEL_SERVICE_NAME=user-service
OTEL_RESOURCE_ATTRIBUTES=environment=production,version=1.2.3,team=platform

# Sampling configuration (1.0 = 100%, 0.1 = 10%)
OTEL_TRACES_SAMPLER=parentbased_traceidratio
OTEL_TRACES_SAMPLER_ARG=1.0
```

### Applying Changes

After modifying `tempo.yaml`:

```bash
cd observability

# Restart all Tempo components
docker-compose -f docker-compose.observability.yml restart tempo-distributor
docker-compose -f docker-compose.observability.yml restart tempo-ingester
docker-compose -f docker-compose.observability.yml restart tempo-querier
docker-compose -f docker-compose.observability.yml restart tempo-query-frontend
docker-compose -f docker-compose.observability.yml restart tempo-metrics-generator

# Or restart all at once
docker-compose -f docker-compose.observability.yml restart
```

---

## Loki Configuration

Loki uses the **default configuration** and requires **no changes** for new services.

### Why No Configuration is Needed

Loki is a **log aggregation system** that:
- ✅ Accepts logs from Promtail (already configured)
- ✅ Indexes logs by labels (automatically from Promtail)
- ✅ Stores logs efficiently
- ✅ Provides query interface for Grafana

### When to Modify Loki Configuration

You may want to customize Loki for:

#### 1. Retention Policies

Create a custom Loki config file:

```yaml
# observability/loki-config.yaml
auth_enabled: false

server:
  http_listen_port: 3100

ingester:
  lifecycler:
    ring:
      kvstore:
        store: inmemory
      replication_factor: 1
  chunk_idle_period: 5m
  chunk_retain_period: 30s

schema_config:
  configs:
    - from: 2024-01-01
      store: boltdb-shipper
      object_store: filesystem
      schema: v11
      index:
        prefix: index_
        period: 24h

storage_config:
  boltdb_shipper:
    active_index_directory: /loki/index
    cache_location: /loki/cache
    shared_store: filesystem
  filesystem:
    directory: /loki/chunks

# Retention configuration
limits_config:
  retention_period: 168h  # Keep logs for 7 days
  
# Compactor for applying retention
compactor:
  working_directory: /loki/compactor
  shared_store: filesystem
  compaction_interval: 10m
  retention_enabled: true
  retention_delete_delay: 2h
  retention_delete_worker_count: 150
```

Update `docker-compose.observability.yml`:

```yaml
loki:
  image: grafana/loki:latest
  container_name: mgen-loki
  ports:
    - "3100:3100"
  command: -config.file=/etc/loki/config.yaml  # Changed
  volumes:
    - loki_data:/loki
    - ../observability/loki-config.yaml:/etc/loki/config.yaml  # Added
  networks:
    - mgen-network
```

#### 2. Multi-Tenancy

Enable tenant-based log separation:

```yaml
# loki-config.yaml
auth_enabled: true  # Enable multi-tenancy

# In Promtail config, add tenant ID
clients:
  - url: http://loki:3100/loki/api/v1/push
    tenant_id: team-platform  # Add tenant ID
```

#### 3. Performance Tuning

For high-volume logging:

```yaml
limits_config:
  ingestion_rate_mb: 10        # Max ingestion rate per tenant
  ingestion_burst_size_mb: 20  # Burst size
  max_streams_per_user: 10000  # Max unique label combinations
  max_query_length: 721h       # Max query time range
  max_query_parallelism: 32    # Parallel query workers
```

### Applying Changes

```bash
cd observability
docker-compose -f docker-compose.observability.yml restart loki

# Verify Loki is running
curl http://localhost:3100/ready
```

---

## Complete Example: Adding "Order Service"

Let's walk through adding a complete new service with full observability.

### Step 1: Generate the Service

```bash
cd microservices
mgen generate --layout microservices --use-shared-libs order-service.yaml
```

### Step 2: Configure Prometheus (Required)

Edit `observability/prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'simple-service'
    static_configs:
      - targets: ['host.docker.internal:8080', 'simple-service:8080']
        labels:
          service: 'simple-service'
          environment: 'development'

  # NEW: Order service
  - job_name: 'order-service'
    static_configs:
      - targets: ['host.docker.internal:8082', 'order-service:8082']
        labels:
          service: 'order-service'
          environment: 'development'
          team: 'commerce'

  - job_name: 'prometheus'
    static_configs:
      - targets: ['localhost:9090']
```

### Step 3: Configure Promtail (Optional - Only if Using Host File Logs)

Edit `observability/promtail-config.yml`:

```yaml
scrape_configs:
  # ... existing configs ...

  # NEW: Only needed if order-service writes to log files on host
  - job_name: order-service-host
    static_configs:
      - targets:
          - localhost
        labels:
          job: order-service
          service: order-service
          team: commerce
          __path__: /var/log/order-service/*.log
    pipeline_stages:
      - json:
          expressions:
            level: level
            msg: msg
            caller: caller
            ts: ts
      - labels:
          level:
      - timestamp:
          source: ts
          format: Unix
```

> [!NOTE]
> If running in Docker, **skip this step**. Promtail will auto-discover the container.

### Step 4: Configure Service Environment

Edit `order-service/.env`:

```bash
# Database
DATABASE_URL=mongodb://admin:password@mongodb:27017

# Server
PORT=8082
LOG_LEVEL=info

# OpenTelemetry - No changes needed!
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
OTEL_SERVICE_NAME=order-service
```

### Step 5: Restart Observability Stack

```bash
cd observability

# Restart Prometheus to pick up new scrape config
docker-compose -f docker-compose.observability.yml restart prometheus

# Restart Promtail if you modified its config
docker-compose -f docker-compose.observability.yml restart promtail

# Tempo and Loki don't need restart
```

### Step 6: Start the Service

```bash
cd order-service

# Option A: Run locally
go mod tidy
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
go run cmd/server/main.go

# Option B: Run in Docker
docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up
```

### Step 7: Verify Observability

```bash
# 1. Check Prometheus targets
curl http://localhost:9090/api/v1/targets | jq '.data.activeTargets[] | select(.labels.service=="order-service")'

# 2. Query logs in Loki
curl -G -s "http://localhost:3100/loki/api/v1/query" \
  --data-urlencode 'query={service="order-service"}' | jq

# 3. Check Promtail targets
curl http://localhost:9080/targets

# 4. Generate a trace and check Tempo
curl http://localhost:8082/orders
# Then query in Grafana: service.name = "order-service"
```

---

## Advanced Configurations

### Custom Log Pipelines

Create service-specific log processing:

```yaml
# Promtail: Extract custom fields from logs
- job_name: payment-service
  static_configs:
    - targets: [localhost]
      labels:
        service: payment-service
        __path__: /var/log/payment/*.log
  pipeline_stages:
    - json:
        expressions:
          level: level
          msg: msg
          transaction_id: transaction_id    # Custom field
          amount: amount                    # Custom field
          currency: currency                # Custom field
    - labels:
        level:
        currency:  # Add currency as label for filtering
    - output:
        source: msg
```

### Trace Sampling Strategies

Configure different sampling for different services:

```yaml
# In service .env
# Always sample (development)
OTEL_TRACES_SAMPLER=always_on

# Never sample (disable tracing)
OTEL_TRACES_SAMPLER=always_off

# Sample 10% of traces (production)
OTEL_TRACES_SAMPLER=traceidratio
OTEL_TRACES_SAMPLER_ARG=0.1

# Parent-based sampling (follow parent trace decision)
OTEL_TRACES_SAMPLER=parentbased_traceidratio
OTEL_TRACES_SAMPLER_ARG=0.5
```

### Log-Trace Correlation

Ensure logs and traces are correlated:

```go
// In your service code (already included in mgen templates)
import (
    "go.opentelemetry.io/otel/trace"
    "github.com/sirupsen/logrus"
)

func logWithTrace(ctx context.Context, msg string) {
    span := trace.SpanFromContext(ctx)
    logger.WithFields(logrus.Fields{
        "trace_id": span.SpanContext().TraceID().String(),
        "span_id":  span.SpanContext().SpanID().String(),
    }).Info(msg)
}
```

Query correlated logs in Loki:

```logql
{service="order-service"} | json | trace_id="abc123"
```

### Multi-Environment Setup

Separate dev/staging/prod logs:

```yaml
# Promtail
scrape_configs:
  - job_name: production-services
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
    relabel_configs:
      - source_labels: [__meta_docker_container_label_environment]
        regex: production
        action: keep
      - source_labels: [__meta_docker_container_label_environment]
        target_label: environment

  - job_name: development-services
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
    relabel_configs:
      - source_labels: [__meta_docker_container_label_environment]
        regex: development
        action: keep
```

---

## Troubleshooting

### Promtail Issues

#### Logs Not Appearing in Loki

**Check Promtail is running:**
```bash
docker ps | grep promtail
docker logs mgen-promtail
```

**Verify Promtail can reach Loki:**
```bash
docker exec mgen-promtail wget -O- http://loki:3100/ready
```

**Check Promtail targets:**
```bash
curl http://localhost:9080/targets
```

**Common issues:**
- ❌ Log file path doesn't exist → Check `__path__` in config
- ❌ JSON parsing fails → Check log format matches pipeline
- ❌ Docker socket not mounted → Check volumes in docker-compose

#### Promtail Not Discovering Docker Containers

**Solution:**
```bash
# Ensure Docker socket is mounted
docker inspect mgen-promtail | jq '.[0].Mounts[] | select(.Destination=="/var/run/docker.sock")'

# Check Promtail has permission
docker exec mgen-promtail ls -l /var/run/docker.sock
```

### Tempo Issues

#### Traces Not Appearing

**Check service is sending traces:**
```bash
# Enable debug logging in service
export OTEL_LOG_LEVEL=debug
go run cmd/server/main.go
```

**Verify Tempo is receiving traces:**
```bash
docker logs mgen-tempo-distributor | grep "received"
```

**Check OTLP endpoint:**
```bash
# From inside service container
curl http://tempo-distributor:4318/v1/traces

# From host
curl http://localhost:4318/v1/traces
```

**Common issues:**
- ❌ Wrong endpoint → Check `OTEL_EXPORTER_OTLP_ENDPOINT`
- ❌ Network issue → Ensure service is on `mgen-network`
- ❌ Sampling disabled → Check `OTEL_TRACES_SAMPLER`

#### Tempo Components Not Communicating

**Check memberlist:**
```bash
docker logs mgen-tempo-ingester | grep "memberlist"
docker logs mgen-tempo-distributor | grep "ring"
```

**Verify all components are running:**
```bash
docker ps | grep tempo
```

### Loki Issues

#### Cannot Query Logs

**Check Loki is ready:**
```bash
curl http://localhost:3100/ready
curl http://localhost:3100/metrics
```

**Test direct query:**
```bash
curl -G -s "http://localhost:3100/loki/api/v1/query" \
  --data-urlencode 'query={service="order-service"}' \
  --data-urlencode 'limit=10' | jq
```

**Check Loki logs:**
```bash
docker logs mgen-loki
```

### General Debugging

#### View All Observability Logs

```bash
cd observability
docker-compose -f docker-compose.observability.yml logs -f
```

#### Restart Entire Stack

```bash
cd observability
docker-compose -f docker-compose.observability.yml down
docker-compose -f docker-compose.observability.yml up -d
```

#### Check Network Connectivity

```bash
# From a service container
docker exec mgen-order-service ping tempo-distributor
docker exec mgen-order-service ping loki
docker exec mgen-order-service ping prometheus
```

---

## Summary

### Quick Checklist for New Services

When adding a new service:

- [ ] **Prometheus**: Add scrape config in `prometheus.yml` (REQUIRED)
- [ ] **Promtail**: Auto-discovers Docker containers (NO CONFIG NEEDED)
- [ ] **Promtail**: Add host file config only if service runs on host
- [ ] **Tempo**: Auto-accepts traces via OTLP (NO CONFIG NEEDED)
- [ ] **Loki**: Auto-accepts logs from Promtail (NO CONFIG NEEDED)
- [ ] **Service**: Set `OTEL_EXPORTER_OTLP_ENDPOINT` in `.env`
- [ ] **Service**: Set `OTEL_SERVICE_NAME` in `.env`
- [ ] Restart Prometheus after config changes
- [ ] Restart Promtail if config changed
- [ ] Verify in Grafana: metrics, logs, and traces appear

### Configuration Files Reference

| File | Purpose | When to Edit |
|------|---------|--------------|
| `prometheus.yml` | Metrics scraping | ✅ Always (for new services) |
| `promtail-config.yml` | Log collection | ⚠️ Optional (host file logs) |
| `tempo.yaml` | Trace storage | ⚠️ Rarely (advanced config) |
| `loki-config.yaml` | Log storage | ⚠️ Rarely (retention, multi-tenancy) |

### Key Takeaways

> [!TIP]
> **For most new services, you only need to:**
> 1. Add Prometheus scrape config
> 2. Set OTEL environment variables in service
> 3. Restart Prometheus
> 
> Promtail, Tempo, and Loki will automatically handle the rest!

---

## Additional Resources

- [Promtail Configuration](https://grafana.com/docs/loki/latest/clients/promtail/configuration/)
- [Tempo Configuration](https://grafana.com/docs/tempo/latest/configuration/)
- [Loki Configuration](https://grafana.com/docs/loki/latest/configuration/)
- [OpenTelemetry Environment Variables](https://opentelemetry.io/docs/specs/otel/configuration/sdk-environment-variables/)
- [LogQL (Loki Query Language)](https://grafana.com/docs/loki/latest/logql/)
- [TraceQL (Tempo Query Language)](https://grafana.com/docs/tempo/latest/traceql/)
