package generator


func (g *Generator) generateDockerfile() error {
	content, err := g.executeTemplate(dockerfileTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeFile("Dockerfile", content)
}

func (g *Generator) generateDockerCompose() error {
	var content string
	var err error
	if g.layout == "microservices" {
		data := map[string]interface{}{
			"Service":        g.spec.Service,
			"Runtime":        g.spec.Runtime,
			"UseSharedLibs":  g.useSharedLibs,
		}
		content, err = g.executeTemplate(dockerComposeServiceOnlyTemplate, data)
	} else {
		content, err = g.executeTemplate(dockerComposeTemplate, g.spec)
	}
	if err != nil {
		return err
	}
	return g.writeFile("docker-compose.yml", content)
}

func (g *Generator) generateAirConfig() error {
	content, err := g.executeTemplate(airConfigTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeFile(".air.toml", content)
}

func (g *Generator) generateEnvTemplate() error {
	content, err := g.executeTemplate(envTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeFile(".env", content)
}

func (g *Generator) generateDockerIgnore() error {
	content, err := g.executeTemplate(dockerIgnoreTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeFile(".dockerignore", content)
}

// generateObservabilityCompose creates docker-compose.observability.yml in observability/ (microservices layout only).
func (g *Generator) generateObservabilityCompose() error {
	if g.layout != "microservices" {
		return nil
	}
	// When included from service dir, paths are relative to the first file (service's compose), so use ../observability/
	data := map[string]interface{}{
		"Spec":              g.spec,
		"ObservabilityPath": "../observability",
	}
	content, err := g.executeTemplate(dockerComposeObservabilityTemplate, data)
	if err != nil {
		return err
	}
	return g.writeObservabilityFile("docker-compose.observability.yml", content)
}

// generateMicroservicesReadme creates README.md in the microservices root (microservices layout only).
func (g *Generator) generateMicroservicesReadme() error {
	if g.layout != "microservices" {
		return nil
	}
	svc := g.spec.Service.Name
	sharedLibsNote := ""
	if g.useSharedLibs {
		sharedLibsNote = "- **shared-libs/** – Shared libraries (middleware, telemetry, errors, types)\n"
	}
	content := "# Microservices\n\nGenerated microservices layout with shared observability" +
		func() string {
			if g.useSharedLibs {
				return " and shared libraries"
			}
			return ""
		}() + ".\n\n## Structure\n\n" +
		"- **observability/** – Shared observability stack (Tempo, Loki, Prometheus, Grafana, Promtail)\n" +
		sharedLibsNote +
		"- **" + svc + "/** – This service (add more services by running mgen again with different specs)\n\n" +
		"## Quick Start\n\n### 1. Start observability stack (once)\n\n" +
		"```bash\ncd observability\ndocker-compose -f docker-compose.observability.yml up -d\n```\n\n" +
		"### 2. Start a service\n\n" +
		"```bash\ncd " + svc + "\n# Create .env from env-template or copy .env.example\n" +
		"docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up\n```\n\n" +
		"Or run the service locally (with observability stack running):\n\n" +
		"```bash\ncd " + svc + "\ngo mod tidy\nexport OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318\n" +
		"go run cmd/server/main.go\n```\n\n" +
		"### 3. Add another service\n\nGenerate a new service into this folder, then add it to observability/prometheus.yml scrape configs.\n"
	return g.writeBaseFile("README.md", content)
}

const dockerfileTemplate = `############################
# Dev (hot reload) image
############################
FROM golang:{{.Runtime.GoVersion}}-alpine AS dev

WORKDIR /app

# Tools needed for 'go install' and module fetching.
RUN apk add --no-cache ca-certificates git

# Install hot-reload tool.
RUN go install github.com/air-verse/air@v1.61.5

EXPOSE {{.Service.Port}}

# In dev we rely on bind-mounting the source (docker-compose) and 'air' will:
# - rebuild on changes
# - restart the binary
# Create tmp directory, download dependencies, do initial build, then start air
CMD sh -c "mkdir -p tmp && go mod download && go build -o ./tmp/{{.Service.Name}} ./cmd/server/main.go && air -c .air.toml"

############################
# Build (production) image
############################
FROM golang:{{.Runtime.GoVersion}}-alpine AS builder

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
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -o {{.Service.Name}} \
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

COPY --from=builder --chown=appuser:appuser /app/{{.Service.Name}} .

EXPOSE {{.Service.Port}}

USER appuser

CMD ["./{{.Service.Name}}"]
`

const dockerComposeTemplate = `version: '3.8'

services:
  # MongoDB for data persistence
  mongodb:
    image: mongo:7
    container_name: mgen-mongodb
    ports:
      - "27017:27017"
    environment:
      MONGO_INITDB_ROOT_USERNAME: admin
      MONGO_INITDB_ROOT_PASSWORD: password
    volumes:
      # Persistent volume for MongoDB data - survives container restarts and removals
      - mongodb_data:/data/db
      # Optional: Mount config directory if you need custom MongoDB config
      # - ./mongodb.conf:/etc/mongod.conf:ro
    networks:
      - mgen-network
    restart: unless-stopped
    healthcheck:
      test: echo 'db.runCommand("ping").ok' | mongosh localhost:27017/test --quiet
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 40s

  # {{.Service.Name | toTitle}} Service
  {{.Service.Name}}:
    build:
      context: .
      dockerfile: Dockerfile
      target: dev
    container_name: mgen-{{.Service.Name}}
    ports:
      - "{{.Service.Port}}:{{.Service.Port}}"
    env_file:
      - .env
    environment:
      - LOG_LEVEL=debug
      - OTEL_EXPORTER_OTLP_ENDPOINT=http://tempo-distributor:4318
      - OTEL_SERVICE_NAME={{.Service.Name}}
    volumes:
      - ./:/app
      - {{.Service.Name | replaceHyphens}}_go_mod_cache:/go/pkg/mod
      - {{.Service.Name | replaceHyphens}}_go_build_cache:/root/.cache/go-build
    depends_on:
      - mongodb
      - tempo-distributor
    networks:
      - mgen-network

  # Tempo Distributor (multi-instance mode)
  tempo-distributor:
    image: grafana/tempo:latest
    container_name: mgen-tempo-distributor
    user: "0:0"
    extra_hosts:
      - "host.docker.internal:host-gateway"
    command: [ "-config.file=/etc/tempo.yaml", "-target=distributor" ]
    volumes:
      - ./tempo.yaml:/etc/tempo.yaml
    ports:
      - "4317:4317"  # OTLP gRPC
      - "4318:4318"  # OTLP HTTP
      - "7947:7946"  # Memberlist port (different external port to avoid conflict)
    networks:
      - mgen-network
    hostname: tempo-distributor
    depends_on:
      - tempo-ingester

  # Tempo Ingester (multi-instance mode)
  tempo-ingester:
    image: grafana/tempo:latest
    container_name: mgen-tempo-ingester
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=ingester" ]
    volumes:
      - ./tempo.yaml:/etc/tempo.yaml
      - tempo_data:/tmp/tempo
    ports:
      - "7946:7946"  # Memberlist port for ring coordination
    networks:
      - mgen-network
    hostname: tempo-ingester
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:3200/ready"]
      interval: 5s
      timeout: 3s
      retries: 10
      start_period: 30s

  # Tempo Query Frontend (multi-instance mode)
  tempo-query-frontend:
    image: grafana/tempo:latest
    container_name: mgen-tempo-query-frontend
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=query-frontend" ]
    volumes:
      - ./tempo.yaml:/etc/tempo.yaml
    ports:
      - "9095:9095"  # Frontend gRPC
    networks:
      - mgen-network
    hostname: tempo-query-frontend
    depends_on:
      - tempo-ingester
      - tempo-distributor

  # Tempo Metrics Generator (multi-instance mode)
  tempo-metrics-generator:
    image: grafana/tempo:latest
    container_name: mgen-tempo-metrics-generator
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=metrics-generator" ]
    volumes:
      - ./tempo.yaml:/etc/tempo.yaml
      - tempo_data:/tmp/tempo
    networks:
      - mgen-network
    hostname: tempo-metrics-generator
    depends_on:
      - tempo-ingester
      - prometheus

  # Tempo Querier (multi-instance mode)
  tempo-querier:
    image: grafana/tempo:latest
    container_name: mgen-tempo-querier
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=querier" ]
    volumes:
      - ./tempo.yaml:/etc/tempo.yaml
      - tempo_data:/tmp/tempo
    ports:
      - "3200:3200"  # Tempo UI
    networks:
      - mgen-network
    hostname: tempo-querier
    depends_on:
      - tempo-ingester
      - tempo-distributor
      - tempo-query-frontend
      - tempo-metrics-generator

  # Loki for log aggregation
  loki:
    image: grafana/loki:latest
    container_name: mgen-loki
    ports:
      - "3100:3100"
    command: -config.file=/etc/loki/local-config.yaml
    volumes:
      - loki_data:/loki
    networks:
      - mgen-network

  # Promtail for log collection
  promtail:
    image: grafana/promtail:latest
    container_name: mgen-promtail
    user: "0:0"  # Run as root to access Docker socket
    extra_hosts:
      - "host.docker.internal:host-gateway"
    volumes:
      - ./promtail-config.yml:/etc/promtail/config.yml
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - /var/log:/var/log:ro
      - promtail_positions:/tmp
    command: -config.file=/etc/promtail/config.yml
    ports:
      - "9080:9080"
    networks:
      - mgen-network
    depends_on:
      - loki

  # Prometheus for metrics
  prometheus:
    image: prom/prometheus:latest
    container_name: mgen-prometheus
    extra_hosts:
      - "host.docker.internal:host-gateway"  # Allow Prometheus to reach host services
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    ports:
      - "9090:9090"
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      # Required for Tempo metrics-generator remote_write.
      - '--web.enable-remote-write-receiver'
    networks:
      - mgen-network

  # Grafana for visualization
  grafana:
    image: grafana/grafana:latest
    container_name: mgen-grafana
    ports:
      - "3000:3000"
    environment:
      - GF_AUTH_ANONYMOUS_ENABLED=true
      - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana_data:/var/lib/grafana
      - ./grafana/datasources.yml:/etc/grafana/provisioning/datasources/datasources.yml
    networks:
      - mgen-network
    depends_on:
      - prometheus
      - loki
      - tempo-querier
      - tempo-query-frontend

volumes:
  # MongoDB persistent data volume - data persists across container restarts
  mongodb_data:
    driver: local
    # Optional: Use a named volume with specific driver options
    # driver_opts:
    #   type: none
    #   o: bind
    #   device: ./data/mongodb
  tempo_data:
  loki_data:
  prometheus_data:
  grafana_data:
  promtail_positions:
  {{.Service.Name | replaceHyphens}}_go_mod_cache:
  {{.Service.Name | replaceHyphens}}_go_build_cache:

networks:
  mgen-network:
    driver: bridge
`

// dockerComposeServiceOnlyTemplate is used for microservices layout: app + mongodb only.
// Run with: docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up
const dockerComposeServiceOnlyTemplate = `# Service-only compose. Include shared observability when running:
#   docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up
# Or start observability first: cd ../observability && docker-compose -f docker-compose.observability.yml up -d
# Then from this dir: docker-compose up

version: '3.8'

services:
  # MongoDB for this service
  mongodb:
    image: mongo:7
    container_name: mgen-{{.Service.Name}}-mongodb
    ports:
      - "27017:27017"
    environment:
      MONGO_INITDB_ROOT_USERNAME: admin
      MONGO_INITDB_ROOT_PASSWORD: password
    volumes:
      - mongodb_data:/data/db
    networks:
      - mgen-network
    restart: unless-stopped
    healthcheck:
      test: echo 'db.runCommand("ping").ok' | mongosh localhost:27017/test --quiet
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 40s

  # {{.Service.Name | toTitle}} Service
  {{.Service.Name}}:
    build:
      context: .
      dockerfile: Dockerfile
      target: dev
    container_name: mgen-{{.Service.Name}}
    ports:
      - "{{.Service.Port}}:{{.Service.Port}}"
    env_file:
      - .env
    environment:
      - PORT={{.Service.Port}}
      - LOG_LEVEL=debug
      - OTEL_EXPORTER_OTLP_ENDPOINT=http://tempo-distributor:4318
      - OTEL_SERVICE_NAME={{.Service.Name}}
    volumes:
      - ./:/app
      - {{.Service.Name | replaceHyphens}}_go_mod_cache:/go/pkg/mod
      - {{.Service.Name | replaceHyphens}}_go_build_cache:/root/.cache/go-build
      {{- if .UseSharedLibs}}
      # Mount shared-libs so go.mod replace => ../shared-libs resolves in container
      - ../shared-libs:/shared-libs
      {{- end}}
    depends_on:
      mongodb:
        condition: service_healthy
    networks:
      - mgen-network

volumes:
  mongodb_data:
    driver: local
  {{.Service.Name | replaceHyphens}}_go_mod_cache:
  {{.Service.Name | replaceHyphens}}_go_build_cache:

networks:
  mgen-network:
    external: true
    name: mgen-network
`

// dockerComposeObservabilityTemplate is the shared observability stack (microservices layout).
// Paths use ObservabilityPath so when included from a service dir they resolve (e.g. ../observability/tempo.yaml).
const dockerComposeObservabilityTemplate = `# Shared observability stack. Run from observability/:
#   docker-compose -f docker-compose.observability.yml up -d
# Or include from a service: docker-compose -f docker-compose.yml -f ../observability/docker-compose.observability.yml up

version: '3.8'

services:
  tempo-distributor:
    image: grafana/tempo:latest
    container_name: mgen-tempo-distributor
    user: "0:0"
    extra_hosts:
      - "host.docker.internal:host-gateway"
    command: [ "-config.file=/etc/tempo.yaml", "-target=distributor" ]
    volumes:
      - {{.ObservabilityPath}}/tempo.yaml:/etc/tempo.yaml
    ports:
      - "4317:4317"
      - "4318:4318"
      - "7947:7946"
    networks:
      - mgen-network
    hostname: tempo-distributor
    depends_on:
      - tempo-ingester

  tempo-ingester:
    image: grafana/tempo:latest
    container_name: mgen-tempo-ingester
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=ingester" ]
    volumes:
      - {{.ObservabilityPath}}/tempo.yaml:/etc/tempo.yaml
      - tempo_data:/tmp/tempo
    ports:
      - "7946:7946"
    networks:
      - mgen-network
    hostname: tempo-ingester
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:3200/ready"]
      interval: 5s
      timeout: 3s
      retries: 10
      start_period: 30s

  tempo-query-frontend:
    image: grafana/tempo:latest
    container_name: mgen-tempo-query-frontend
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=query-frontend" ]
    volumes:
      - {{.ObservabilityPath}}/tempo.yaml:/etc/tempo.yaml
    ports:
      - "9095:9095"
    networks:
      - mgen-network
    hostname: tempo-query-frontend
    depends_on:
      - tempo-ingester
      - tempo-distributor

  tempo-metrics-generator:
    image: grafana/tempo:latest
    container_name: mgen-tempo-metrics-generator
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=metrics-generator" ]
    volumes:
      - {{.ObservabilityPath}}/tempo.yaml:/etc/tempo.yaml
      - tempo_data:/tmp/tempo
    networks:
      - mgen-network
    hostname: tempo-metrics-generator
    depends_on:
      - tempo-ingester
      - prometheus

  tempo-querier:
    image: grafana/tempo:latest
    container_name: mgen-tempo-querier
    user: "0:0"
    command: [ "-config.file=/etc/tempo.yaml", "-target=querier" ]
    volumes:
      - {{.ObservabilityPath}}/tempo.yaml:/etc/tempo.yaml
      - tempo_data:/tmp/tempo
    ports:
      - "3200:3200"
    networks:
      - mgen-network
    hostname: tempo-querier
    depends_on:
      - tempo-ingester
      - tempo-distributor
      - tempo-query-frontend
      - tempo-metrics-generator

  loki:
    image: grafana/loki:latest
    container_name: mgen-loki
    ports:
      - "3100:3100"
    command: -config.file=/etc/loki/local-config.yaml
    volumes:
      - loki_data:/loki
    networks:
      - mgen-network

  promtail:
    image: grafana/promtail:latest
    container_name: mgen-promtail
    user: "0:0"
    extra_hosts:
      - "host.docker.internal:host-gateway"
    volumes:
      - {{.ObservabilityPath}}/promtail-config.yml:/etc/promtail/config.yml
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - /var/log:/var/log:ro
      - promtail_positions:/tmp
    command: -config.file=/etc/promtail/config.yml
    ports:
      - "9080:9080"
    networks:
      - mgen-network
    depends_on:
      - loki

  prometheus:
    image: prom/prometheus:latest
    container_name: mgen-prometheus
    extra_hosts:
      - "host.docker.internal:host-gateway"
    volumes:
      - {{.ObservabilityPath}}/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    ports:
      - "9090:9090"
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.enable-remote-write-receiver'
    networks:
      - mgen-network

  grafana:
    image: grafana/grafana:latest
    container_name: mgen-grafana
    ports:
      - "3000:3000"
    environment:
      - GF_AUTH_ANONYMOUS_ENABLED=true
      - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana_data:/var/lib/grafana
      - {{.ObservabilityPath}}/grafana/datasources.yml:/etc/grafana/provisioning/datasources/datasources.yml
    networks:
      - mgen-network
    depends_on:
      - prometheus
      - loki
      - tempo-querier
      - tempo-query-frontend

volumes:
  tempo_data:
  loki_data:
  prometheus_data:
  grafana_data:
  promtail_positions:

networks:
  mgen-network:
    name: mgen-network
    driver: bridge
`

const airConfigTemplate = `root = "."
tmp_dir = "tmp"

[build]
  prebuild_cmd = ["go mod download"]
  cmd = "go build -o ./tmp/{{.Service.Name}} ./cmd/server/main.go"
  bin = "./tmp/{{.Service.Name}}"
  delay = 250
  exclude_dir = ["tmp", ".git", "vendor"]
  include_ext = ["go", "mod", "sum", "yaml", "yml", "json", "env"]

[log]
  time = true

[misc]
  clean_on_exit = true
`

const envTemplate = `# Environment Variables
# This file is loaded automatically by the application
# For production, use actual environment variables instead

{{range .Env}}
# {{.Name}}
{{if eq .Name "DATABASE_URL"}}{{.Name}}=mongodb://admin:password@mongodb:27017{{else if .Sensitive}}{{.Name}}=your-secret-here-use-strong-random-string{{else}}{{.Name}}={{if eq .Type "string"}}your-value-here{{else}}{{.Type}}-value{{end}}{{end}}
{{end}}

# Server Configuration
PORT={{.Service.Port}}
LOG_LEVEL=info

# OpenTelemetry Configuration
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
OTEL_SERVICE_NAME={{.Service.Name}}
`

const dockerIgnoreTemplate = `# Git
.git
.gitignore
.gitattributes

# Documentation
*.md
README.md
LICENSE

# IDE
.vscode
.idea
*.swp
*.swo
*~

# Docker
Dockerfile
.dockerignore
docker-compose.yml

# CI/CD
.github
.gitlab-ci.yml

# Development
.air.toml
.env
.env.local
*.log

# Test files
*_test.go
test/
tests/

# Build artifacts
*.exe
*.exe~
*.dll
*.so
*.dylib
{{.Service.Name}}

# Monitoring configs (if not needed in image)
prometheus.yml
promtail-config.yml
tempo.yaml
grafana/

# Temporary files
tmp/
temp/
*.tmp
`
