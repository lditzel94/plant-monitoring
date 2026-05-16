# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make deps            # Download and tidy Go modules
make build           # Build binary to bin/plant-monitoring
make run             # Run the application
make test            # Run unit tests with coverage
make test-integration # Run integration tests (requires Docker)
make lint            # Run golangci-lint
make fmt             # Format code with goimports
make vet             # Run go vet

make docker-up       # Start all infrastructure services
make docker-down     # Stop all infrastructure services
make migrate-up      # Apply database migrations
make migrate-down    # Rollback database migrations
make migrate-create NAME=<name>  # Create a new migration

make dev             # Start infrastructure + run app (combined)
make ci              # Full CI pipeline: deps + lint + test
make install-tools   # Install golangci-lint, goimports, migrate CLI
```

## Architecture

Clean Architecture / Hexagonal Architecture with three layers:

**Domain** (`internal/domain/`) — pure business logic, no external dependencies. Contains entities and port interfaces (Repository, AlertDispatcher, SensorIngestion, LLMClient, VisionAnalyzer, Orchestrator) for each bounded context: `plant`, `sensor`, `care`, `alert`, `health`, `agent`.

**Application** (`internal/application/`) — use cases and orchestration. Services implement business workflows by depending only on domain ports. `SensorIngestionHandler` bridges MQTT messages into the sensor service.

**Infrastructure** (`internal/infrastructure/`) — adapters implementing domain ports: PostgreSQL via pgx/v5, Chi HTTP router, Eclipse Paho MQTT client, Viper config, Zap logging, Prometheus metrics, OpenTelemetry tracing.

### Dependency Injection

All wiring happens in `cmd/server/main.go` using **uber/fx**. New components must be registered as fx providers. Lifecycle hooks (start/stop) are attached via `fx.Lifecycle`.

### Data Flows

- **HTTP**: Chi handler → Application service → Domain port → PostgreSQL adapter
- **MQTT**: Paho client → `SensorIngestionHandler` → `SensorService` → `SensorRepository`
- **AI/Health**: `HealthService` → `AgentOrchestrator` → `LLMClient` + `VisionAnalyzer`

### Current State

Repository implementations, LLM/vision adapters, and most HTTP handlers are **not yet implemented** (placeholder structs exist). The domain model, DB schema, and observability stack are complete. The next implementation phase uses sqlc for repository generation.

## Configuration

Config is loaded from `configs/config.yaml` with environment variable overrides using `APP_` prefix (e.g., `APP_DATABASE_PASSWORD`). Secrets (API keys for LLM/vision) are expected as environment variables, never in the config file.

Infrastructure services via Docker Compose: PostgreSQL (5432), Mosquitto MQTT (1883), Jaeger UI (16686), Prometheus (9091), Grafana (3000, admin/admin).

## Error Handling

Wrap errors with context using `fmt.Errorf("operation context: %w", err)`. Use sentinel errors with `errors.Is()`. Domain errors must not leak infrastructure details up the stack.

## Concurrency

Follow Go's concurrency philosophy: prefer communicating via channels over sharing memory with mutexes. Goroutines are cheap — use them freely, but always define ownership of data and ensure goroutines have a clear shutdown path (context cancellation or done channel).
