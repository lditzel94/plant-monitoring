# Plant Monitoring Backend

Production-grade Go backend for IoT plant monitoring with AI-powered health assessment.

## What it does

- Ingests real-time sensor data (temperature, humidity, light, soil moisture) from IoT devices over MQTT
- Stores time-series readings in PostgreSQL, optimized for time-range queries
- Evaluates configurable alert rules and dispatches notifications
- Provides a REST API for plant management, care logging, and health assessments
- Exposes extension points for LLM and vision AI integration (health diagnosis, image analysis)

## Tech stack

| Concern | Choice |
|---|---|
| Language | Go (latest stable) |
| HTTP | Chi router + net/http |
| Database | PostgreSQL 17 + pgx/v5 |
| Migrations | golang-migrate |
| Messaging | MQTT (Eclipse Paho) |
| Config | Viper |
| DI | uber/fx |
| Logging | Zap |
| Metrics | Prometheus |
| Tracing | OpenTelemetry + Jaeger |

## Quick start

Prerequisites: Go 1.21+, Docker, Make.

```bash
make deps          # install Go dependencies
make docker-up     # start PostgreSQL, MQTT, Jaeger, Prometheus, Grafana
make migrate-up    # apply database schema
make run           # start the application
```

The API will be available at `http://localhost:8080`. See [Getting Started](docs/guides/getting-started.md) for the full setup walkthrough, MQTT testing, and troubleshooting.

## Services

| Service | URL | Notes |
|---|---|---|
| API | http://localhost:8080 | REST API + health checks |
| Metrics | http://localhost:9090/metrics | Prometheus format |
| Prometheus | http://localhost:9091 | Metrics dashboard |
| Jaeger | http://localhost:16686 | Distributed tracing UI |
| Grafana | http://localhost:3000 | Dashboards (admin/admin) |
| MQTT | tcp://localhost:1883 | IoT sensor ingestion |
| MQTT Dashboard | http://localhost:8888 | Browser-based MQTT message viewer |

## Documentation

- [Getting Started](docs/guides/getting-started.md) — full setup, MQTT testing, troubleshooting
- [Configuration](docs/guides/configuration.md) — all config options and environment variables
- [Development](docs/guides/development.md) — adding features, testing, contributing patterns
- [Architecture](docs/ARCHITECTURE.md) — clean architecture layers, data flows, AI extension points

## Project status

The full infrastructure foundation is in place. Business logic is ready to be built on top.

**Complete:** domain entities and ports, application services skeleton, HTTP server, MQTT client, PostgreSQL connection, database migrations, observability stack (structured logging, Prometheus metrics, OpenTelemetry tracing), Docker Compose dev stack, graceful shutdown, AI agent extension points.

**Not yet implemented:** repository adapters (ready for sqlc generation), LLM and vision adapters, agent orchestration logic, authentication, rate limiting, background jobs.
