package generator

func (g *Generator) generatePrometheusConfig() error {
	content, err := g.executeTemplate(prometheusConfigTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeObservabilityFile("prometheus.yml", content)
}

func (g *Generator) generateTempoConfig() error {
	content, err := g.executeTemplate(tempoConfigTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeObservabilityFile("tempo.yaml", content)
}

func (g *Generator) generatePromtailConfig() error {
	content, err := g.executeTemplate(promtailConfigTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeObservabilityFile("promtail-config.yml", content)
}

func (g *Generator) generateGrafanaDatasources() error {
	content, err := g.executeTemplate(grafanaDatasourcesTemplate, g.spec)
	if err != nil {
		return err
	}
	return g.writeObservabilityFile("grafana/datasources.yml", content)
}

const prometheusConfigTemplate = `global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: '{{.Service.Name}}'
    static_configs:
      - targets: ['host.docker.internal:{{.Service.Port}}']  # Host machine service
        labels:
          service: '{{.Service.Name}}' 
          environment: 'development'

  - job_name: 'prometheus'
    static_configs:           
      - targets: ['localhost:9090']
`

const tempoConfigTemplate = `server:
  http_listen_port: 3200

distributor:
  receivers:
    otlp:
      protocols:
        grpc:
          endpoint: 0.0.0.0:4317
        http:
          endpoint: 0.0.0.0:4318

ingester:
  lifecycler:
    ring:
      kvstore:
        store: memberlist
      replication_factor: 1
    num_tokens: 128
    heartbeat_period: 5s
    heartbeat_timeout: 1m
    observe_period: 10s
    join_after: 0s
    min_ready_duration: 0s
  max_block_duration: 5m
  max_block_bytes: 1048576

memberlist:
  abort_if_cluster_join_fails: false
  bind_port: 7946
  # Explicitly list all Tempo components for ring discovery
  join_members:
    - tempo-ingester:7946
    - tempo-distributor:7946
    - tempo-querier:7946
    - tempo-query-frontend:7946
    - tempo-metrics-generator:7946

querier:
  frontend_worker:
    frontend_address: tempo-query-frontend:9095

query_frontend:
  search:
    max_duration: 0s
  # Enable metrics queries from traces
  trace_by_id:
    # Tempo requires frontend query shards to be between 2 and 100000.
    query_shards: 2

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

# Enable metrics generator for TraceQL metrics queries
metrics_generator:
  registry:
    external_labels:
      source: tempo
      cluster: docker-compose
  storage:
    path: /tmp/tempo/generator/wal
    remote_write:
      - url: http://prometheus:9090/api/v1/write
        send_exemplars: true

overrides:
  defaults:
    metrics_generator:
      processors: [service-graphs, span-metrics, 'localblocks']
`

const promtailConfigTemplate = `server:
  http_listen_port: 9080
  grpc_listen_port: 0

positions:
  filename: /tmp/positions.yaml

clients:
  - url: http://loki:3100/loki/api/v1/push

scrape_configs:
  # Scrape logs from host service (if running on host)
  - job_name: {{.Service.Name}}-host
    static_configs:
      - targets:
          - localhost
        labels:
          job: {{.Service.Name}}
          service: {{.Service.Name}}
          __path__: /var/log/{{.Service.Name}}/*.log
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

  # Scrape logs from Docker containers
  - job_name: docker-containers
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
        refresh_interval: 5s
    relabel_configs:
      - source_labels: [__meta_docker_container_name]
        regex: '/(.*)'
        target_label: container
        replacement: '${1}'
      - source_labels: [__meta_docker_container_log_stream]
        target_label: stream
      - source_labels: [__meta_docker_container_label_com_docker_compose_service]
        target_label: compose_service
      - source_labels: [__meta_docker_container_label_com_docker_compose_project]
        target_label: project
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
          fallback_formats:
            - RFC3339
            - RFC3339Nano
`

const grafanaDatasourcesTemplate = `apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://prometheus:9090
    isDefault: true
    editable: true

  - name: Loki
    type: loki
    access: proxy
    url: http://loki:3100
    editable: true

  - name: Tempo
    type: tempo
    access: proxy
    # In distributed Tempo, Grafana should query the query-frontend HTTP API.
    # (The querier participates in reads, but query-frontend serves the public query endpoints.)
    url: http://tempo-query-frontend:3200
    editable: true
    jsonData:
      tracesToLogs:
        datasourceUid: loki
      tracesToMetrics:
        datasourceUid: prometheus
      nodeGraph:
        enabled: true
      search:
        hide: false
      serviceMap:
        datasourceUid: prometheus
      traceQL:
        enabled: true
`
