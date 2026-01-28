# mgen - Microservice Generator

A powerful code generator that creates production-ready Go microservices from a YAML specification.

## Features

- **Complete Service Generation**: Generates fully-functional Go microservices with all necessary components
- **Chi HTTP Router**: Fast and lightweight HTTP router with middleware support
- **MongoDB Integration**: Repository pattern with MongoDB driver
- **Authentication**: JWT (public) and HMAC (service-to-service) authentication
- **Rate Limiting**: Configurable rate limiting per endpoint
- **Observability Stack**:
  - Structured logging with Zap
  - Distributed tracing with OpenTelemetry (Tempo)
  - Metrics with Prometheus
  - Works with Grafana and Loki
- **Service Clients**: Auto-generated HTTP clients for external dependencies
- **Type Safety**: Strongly-typed models and validation
- **Error Handling**: Standardized error types with retry logic

## Installation

```bash
go install github.com/yourusername/mgen/cmd/mgen@latest
```

Or build from source:

```bash
git clone https://github.com/yourusername/mgen
cd mgen
go build -o mgen cmd/mgen/main.go
```

## Quick Start

1. Create a service specification file (see `examples/service.yaml`)

2. Generate your service:

```bash
mgen -input service.yaml -output ./my-service
```

3. Set up the generated service:

```bash
cd my-service
go mod init github.com/yourusername/my-service
go mod tidy
```

4. Configure environment variables:

```bash
export DATABASE_URL="mongodb://localhost:27017"
export JWT_PUBLIC_KEY="your-jwt-public-key"
export SERVICE_AUTH_SECRET="your-hmac-secret"
export BILLING_SERVICE_BASE_URL="http://localhost:8081"
```

5. Run the service:

```bash
go run cmd/server/main.go
```

## Service Specification

The service specification is a multi-document YAML file that defines your microservice. Here's an overview of the sections:

### Service Configuration

```yaml
version: v2
service:
  name: user-service
  module: github.com/acme/user-service
  description: User management service
  port: 8080

runtime:
  language: go
  go_version: "1.23"
  http:
    framework: chi
    base_path: /api/v1
    timeout_ms: 30000
```

### Telemetry

```yaml
telemetry:
  logging:
    provider: zap
    level: info
  tracing:
    provider: otel
    exporter: otlp
    service_name: user-service
  metrics:
    provider: prometheus
    path: /metrics
```

### Environment Variables

```yaml
env:
  - name: DATABASE_URL
    type: string
    required: true
  - name: JWT_PUBLIC_KEY
    type: string
    required: true
```

### Authentication

```yaml
auth:
  strategies:
    public:
      type: jwt
      header: Authorization
      scheme: Bearer
      issuer: https://auth.acme.com
    
    service:
      type: hmac
      signature_header: X-Service-Signature
      identity_header: X-Service-Name
      key_env: SERVICE_AUTH_SECRET
```

### Types

```yaml
types:
  CreateUserRequest:
    fields:
      email: string|email|required
      password: string|min=8|required
  
  UserResponse:
    fields:
      id: uuid
      email: string
      created_at: time
```

### Routes

```yaml
routes:
  - name: CreateUser
    method: POST
    path: /users
    auth:
      allow:
        public:
          required: true
          scopes: [admin]
    rate_limit: public
    body:
      type: CreateUserRequest
    response:
      status: 201
      type: UserResponse
    errors: [BAD_REQUEST, CONFLICT, INTERNAL]
```

### Repositories

```yaml
repositories:
  UserRepository:
    kind: mongodb
    methods:
      - name: Create
        input: CreateUserRequest
        output: User
      - name: GetByID
        input: uuid
        output: User
```

### Services

```yaml
services:
  UserService:
    uses:
      - UserRepository
      - BillingClient
    methods:
      - name: CreateUser
        input: CreateUserRequest
        output: UserResponse
```

### Dependencies

```yaml
dependencies:
  - service: billing-service
    client: http
    auth: service
    base_url_env: BILLING_SERVICE_BASE_URL
    timeout_ms: 5000
    methods:
      - name: GetBillingStatus
        method: GET
        path: /billing/{user_id}
        response:
          type: string
```

## Generated Structure

```
my-service/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── types/
│   │   └── types.go             # Request/response types
│   ├── errors/
│   │   └── errors.go            # Error definitions
│   ├── middleware/
│   │   └── middleware.go        # Auth, logging, tracing, rate limiting
│   ├── telemetry/
│   │   └── telemetry.go         # Observability setup
│   ├── repository/
│   │   └── repository.go        # MongoDB repositories
│   ├── service/
│   │   └── service.go           # Business logic
│   ├── handler/
│   │   └── handler.go           # HTTP handlers
│   ├── client/
│   │   └── client.go            # External service clients
│   └── server/
│       └── server.go            # Server setup and routing
└── go.mod
```

## Observability Stack Setup

### Local Development with Docker Compose

```yaml
version: '3.8'
services:
  mongodb:
    image: mongo:7
    ports:
      - "27017:27017"

  tempo:
    image: grafana/tempo:latest
    command: [ "-config.file=/etc/tempo.yaml" ]
    ports:
      - "4317:4317"  # OTLP gRPC
      - "4318:4318"  # OTLP HTTP

  loki:
    image: grafana/loki:latest
    ports:
      - "3100:3100"

  prometheus:
    image: prom/prometheus:latest
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    ports:
      - "9090:9090"

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    environment:
      - GF_AUTH_ANONYMOUS_ENABLED=true
```

### Prometheus Configuration

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'user-service'
    static_configs:
      - targets: ['host.docker.internal:8080']
```

## CLI Options

```
mgen [flags]

Flags:
  -input string
        Path to service specification YAML file (default "service.yaml")
  -output string
        Output directory for generated code (default "./generated")
  -help
        Show help message
```

## Examples

See the `examples/` directory for complete service specifications:

- `examples/service.yaml` - User service with authentication and external dependencies

## Development

### Building

```bash
go build -o mgen cmd/mgen/main.go
```

### Running Tests

```bash
go test ./...
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Roadmap

- [ ] PostgreSQL support
- [ ] GraphQL API generation
- [ ] gRPC support
- [ ] Kubernetes deployment manifests
- [ ] Database migrations
- [ ] Integration tests generation
- [ ] API documentation generation (OpenAPI/Swagger)
- [ ] Client SDK generation for multiple languages
