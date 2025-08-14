.PHONY: proto build up down demo clean test lint

# Protocol buffer generation
proto:
	@echo "Generating protocol buffer stubs..."
	@mkdir -p proto/generated
	@protoc --proto_path=proto \
		--python_out=proto/generated \
		--grpc_python_out=proto/generated \
		--go_out=proto/generated \
		--go-grpc_out=proto/generated \
		--js_out=import_style=commonjs,binary:proto/generated \
		--grpc-web_out=import_style=commonjs,mode=grpcwebtext:proto/generated \
		proto/*.proto
	@echo "Protocol buffers generated successfully"

# Build all services
build:
	@echo "Building HaikuQL Enterprise services..."
	@docker compose -f ops/docker-compose.yml build
	@echo "All services built successfully"

# Start the enterprise haiku platform
up:
	@echo "Starting HaikuQL Enterprise..."
	@docker compose -f ops/docker-compose.yml up -d
	@echo "Platform is operational. Access metrics at http://localhost:9090"

# Stop all services
down:
	@echo "Shutting down HaikuQL Enterprise..."
	@docker compose -f ops/docker-compose.yml down
	@echo "All services terminated"

# Run demo queries
demo:
	@echo "Executing HaikuQL Enterprise demonstration..."
	@sleep 3  # Allow services to fully initialize
	@./examples/demo.sh
	@echo "Demonstration completed"

# Run tests
test:
	@echo "Running HaikuQL Enterprise test suite..."
	@cd services/syllable-meter-svc && go test ./...
	@cd services/metaphor-orchestrator && npm test
	@cd services/api-gateway && python -m pytest
	@echo "All tests passed"

# Lint all code
lint:
	@echo "Linting HaikuQL Enterprise codebase..."
	@cd services/syllable-meter-svc && go vet ./... && go fmt ./...
	@cd services/metaphor-orchestrator && npm run lint
	@cd services/api-gateway && bash -c "source venv/bin/activate && flake8 main.py --max-line-length=100 && mypy main.py"
	@echo "Code quality validated"

# Clean build artifacts
clean:
	@echo "Cleaning HaikuQL Enterprise artifacts..."
	@docker compose -f ops/docker-compose.yml down --volumes --remove-orphans
	@docker system prune -f
	@rm -rf proto/generated
	@echo "Cleanup completed"