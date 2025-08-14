# HaikuQL Enterprise Developer Guide

## Architecture Overview

HaikuQL Enterprise transforms SQL queries into 5-7-5 syllable haiku poetry through a sophisticated microservices architecture.

### Core Services

#### 1. Syllable Meter Service (Go)
- **Port**: 50051 (gRPC), 9102 (metrics)
- **Purpose**: Authoritative syllable counting with TDD validation
- **Location**: `services/syllable-meter-svc/`
- **Key Files**:
  - `syllable.go` - Core syllable counting algorithm
  - `syllable_test.go` - Comprehensive test suite
  - `server.go` - gRPC server with Prometheus metrics

#### 2. Metaphor Orchestrator Service (TypeScript/Node.js)
- **Port**: 50052 (gRPC), 9103 (metrics)
- **Purpose**: Theme-based metaphor selection with feature flags
- **Location**: `services/metaphor-orchestrator/`
- **Key Files**:
  - `src/server.ts` - Main service implementation
  - `tsconfig.json` - TypeScript configuration

#### 3. API Gateway Service (FastAPI/Python)
- **Port**: 8000 (HTTP)
- **Purpose**: REST endpoint for SQL-to-haiku transformation
- **Location**: `services/api-gateway/`
- **Key Files**:
  - `main.py` - FastAPI application with haiku generation logic
  - `requirements.txt` - Python dependencies

### Supporting Infrastructure

#### Protocol Buffers
- **Location**: `proto/`
- **Files**: `meter.proto`, `orchestrator.proto`
- **Generated**: `proto/generated/` (auto-generated gRPC stubs)

#### Lexicon Package
- **Location**: `packages/lexicon/`
- **Themes**: seas.json, stars.json, silos.json
- **Exceptions**: exceptions.json (syllable overrides)

#### Docker Orchestration
- **Location**: `ops/`
- **Main**: `docker-compose.yml`
- **Config**: `prometheus.yml`, `tempo.yaml`

## Development Setup

### Prerequisites
- Go 1.23+
- Node.js 18+
- Python 3.12+
- Docker & Docker Compose
- Protocol Buffers compiler

### Quick Start
```bash
# Clone repository
git clone git@github.com:LaughingKuma/HaikuQL-Enterprise.git
cd HaikuQL-Enterprise

# Generate protocol buffers
make proto

# Build all services
make build

# Start platform
make up

# Run demonstration
make demo

# Stop platform
make down
```

### Local Development

#### Go Service Development
```bash
cd services/syllable-meter-svc
go test -v                    # Run tests
go run .                      # Start locally
go build -o syllable-meter-svc # Build binary
```

#### TypeScript Service Development
```bash
cd services/metaphor-orchestrator
npm install                   # Install dependencies
npm run build                 # Compile TypeScript
npm run dev                   # Start with hot reload
npm run lint                  # Type checking
```

#### Python Service Development
```bash
cd services/api-gateway
python -m venv venv
source venv/bin/activate
pip install -r requirements.txt
uvicorn main:app --reload     # Start with hot reload
```

## API Reference

### REST API (Port 8000)

#### Transform SQL to Haiku
```http
POST /v1/haiku
Content-Type: application/json

{
  "sql": "SELECT count(*) FROM users",
  "theme": "seas"
}
```

**Response:**
```json
{
  "haiku": [
    "select waves count",
    "tide pools whisper through count soft",
    "salt ledgers deep soft"
  ],
  "syllables": [5, 7, 5],
  "theme": "seas",
  "processing_time_ms": 42
}
```

#### Health Check
```http
GET /health
```

### Available Themes
- `seas` - Maritime metaphors
- `stars` - Cosmic metaphors  
- `silos` - Agricultural metaphors

## Testing

### Unit Tests
```bash
# Go tests
cd services/syllable-meter-svc && go test -v

# TypeScript tests
cd services/metaphor-orchestrator && npm test

# Python tests
cd services/api-gateway && python -m pytest
```

### Integration Tests
```bash
# Full platform test
make up && make demo
```

## Code Quality

### Linting
```bash
make lint  # Lint all services
```

Individual service linting:
```bash
# Go
cd services/syllable-meter-svc && go vet ./... && go fmt ./...

# TypeScript
cd services/metaphor-orchestrator && npm run lint

# Python
cd services/api-gateway && source venv/bin/activate && flake8 main.py && mypy main.py
```

## Monitoring & Observability

### Metrics
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (admin/haikuql123)
- **Tempo**: http://localhost:3200

### Service Endpoints
| Service | Health | Metrics |
|---------|--------|---------|
| API Gateway | :8000/health | :8000/metrics |
| Syllable Meter | :50051 | :9102/metrics |
| Metaphor Orchestrator | :50052 | :9103/metrics |

## Configuration

### Environment Variables
- `FLAG_FAMILY` - Default theme (seas/stars/silos)
- `METER_SERVICE_URL` - Syllable service address
- `ORCHESTRATOR_SERVICE_URL` - Orchestrator service address

### Feature Flags
Runtime theme switching via `FLAG_FAMILY` environment variable in Metaphor Orchestrator.

## Troubleshooting

### Common Issues

#### Service Won't Start
```bash
docker compose -f ops/docker-compose.yml logs <service-name>
```

#### gRPC Connection Errors
```bash
# Verify services are running
docker ps

# Check network connectivity
docker compose -f ops/docker-compose.yml exec api-gateway ping syllable-meter-svc
```

#### Build Failures
```bash
# Clean and rebuild
make clean && make build
```

### Performance Tuning
- Target P95 latency: <300ms
- Syllable accuracy: 100%
- Availability: 99.9%

## Contributing

1. Follow TDD practices for new features
2. Maintain 100% syllable counting accuracy
3. Add metrics for new endpoints
4. Update documentation for API changes
5. Use enterprise-grade commit messages

## Architecture Decisions

### Why Microservices?
- Separation of concerns (syllable counting vs. metaphor selection)
- Independent scaling and deployment
- Technology diversity (Go for performance, TypeScript for flexibility, Python for API)

### Why gRPC?
- Type-safe inter-service communication
- High performance binary protocol
- Built-in load balancing and health checking

### Why These Technologies?
- **Go**: High-performance syllable counting with excellent concurrency
- **TypeScript**: Type-safe JavaScript with excellent tooling
- **Python/FastAPI**: Rapid API development with automatic OpenAPI docs

## Future Enhancements

### Phase 2 Features
- Database persistence for lexicon
- Advanced SQL parsing with AST analysis
- Machine learning for improved metaphor selection
- Multi-language haiku support
- Real-time streaming haiku generation

### Scaling Considerations
- Horizontal scaling with Kubernetes
- Database sharding for lexicon data
- CDN for static assets
- Load balancing for API gateway