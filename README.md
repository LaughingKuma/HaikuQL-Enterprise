# HaikuQL Enterprise

A production-grade microservices platform for transforming SQL queries into 5-7-5 syllable haiku poetry.

## Architecture Overview

HaikuQL Enterprise consists of three core microservices orchestrated via Docker Compose:

- **API Gateway** (FastAPI/Python): REST endpoint for SQL-to-haiku transformation
- **Syllable Meter Service** (Go): Authoritative syllable counting via gRPC
- **Metaphor Orchestrator** (TypeScript): Theme-based metaphor selection with feature flags

## Quick Start

```bash
# Build and start all services
make up

# Run demonstration
make demo

# Stop all services
make down
```

## API Usage

### Transform SQL to Haiku

```bash
curl -X POST http://localhost:8000/v1/haiku \
  -H "Content-Type: application/json" \
  -d '{"sql": "SELECT count(*) FROM users", "theme": "seas"}'
```

**Response:**
```json
{
  "haiku": [
    "select waves count slowly",
    "tide pools whisper through users",
    "salt ledgers softly"
  ],
  "syllables": [5, 7, 5],
  "theme": "seas",
  "processing_time_ms": 42
}
```

### Available Themes

- `seas`: Maritime metaphors for data operations
- `stars`: Cosmic metaphors for data queries  
- `silos`: Agricultural metaphors for data storage

## Service Endpoints

| Service | Port | Protocol | Purpose |
|---------|------|----------|---------|
| API Gateway | 8000 | HTTP | REST API |
| Syllable Meter | 50051 | gRPC | Syllable counting |
| Metaphor Orchestrator | 50052 | gRPC | Theme selection |
| Prometheus | 9090 | HTTP | Metrics collection |
| Grafana | 3000 | HTTP | Observability dashboard |
| Tempo | 3200 | HTTP | Distributed tracing |

## Development

### Prerequisites

- Go 1.21+
- Node.js 18+
- Python 3.12+
- Docker & Docker Compose
- Protocol Buffers compiler

### Local Development

```bash
# Generate protocol buffer stubs
make proto

# Run tests
make test

# Lint code
make lint

# Build services
make build
```

### Testing

```bash
# Run syllable meter service tests
cd services/syllable-meter-svc && go test -v

# Run metaphor orchestrator tests
cd services/metaphor-orchestrator && npm test

# Run API gateway tests
cd services/api-gateway && python -m pytest
```

## Configuration

### Environment Variables

- `FLAG_FAMILY`: Default theme family (seas|stars|silos)
- `METER_SERVICE_URL`: Syllable meter service address
- `ORCHESTRATOR_SERVICE_URL`: Metaphor orchestrator service address

### Feature Flags

The Metaphor Orchestrator supports runtime theme switching via the `FLAG_FAMILY` environment variable.

## Monitoring

### Metrics

All services expose Prometheus metrics:

- Request counts and latencies
- Syllable counting accuracy
- Theme selection distribution
- Error rates

### Tracing

Distributed tracing via OpenTelemetry and Tempo provides end-to-end request visibility.

### Dashboards

Grafana dashboards available at http://localhost:3000 (admin/haikuql123)

## Performance

Target SLAs:
- P95 latency: <300ms
- Syllable accuracy: 100%
- Availability: 99.9%

## Deployment

### Docker Compose (Development)

```bash
make up
```

### Production Considerations

- Configure external databases for lexicon storage
- Set up load balancers for API Gateway
- Configure persistent volumes for metrics storage
- Implement proper secret management
- Enable TLS for all external communications

## Troubleshooting

### Common Issues

**Service startup failures:**
```bash
# Check service logs
docker compose -f ops/docker-compose.yml logs <service-name>

# Verify network connectivity
docker compose -f ops/docker-compose.yml exec api-gateway ping syllable-meter-svc
```

**gRPC connection errors:**
- Verify services are running: `docker ps`
- Check port bindings: `netstat -tulpn`
- Validate gRPC health: `grpc_health_probe -addr=localhost:50051`

## Contributing

1. Follow TDD practices for all new features
2. Maintain 100% syllable counting accuracy
3. Add metrics for all new endpoints
4. Update documentation for API changes
5. Use enterprise-grade commit messages

## License

Enterprise Internal Use Only. All rights reserved.