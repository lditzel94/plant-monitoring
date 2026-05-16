# Getting Started

This guide walks you through running the plant monitoring backend locally from scratch.

## Prerequisites

- **Go 1.21+** — [download](https://golang.org/dl/)
- **Docker and Docker Compose** — [download](https://www.docker.com/products/docker-desktop)
- **Make** — pre-installed on macOS/Linux; on Windows use WSL or [GnuWin32](https://gnuwin32.sourceforge.net/packages/make.htm)

## 1. Install dependencies

```bash
make deps           # download Go modules
make install-tools  # install golangci-lint, goimports, migrate CLI
```

## 2. Start infrastructure

All backing services run via Docker Compose:

```bash
make docker-up
```

This starts six containers: PostgreSQL, Mosquitto (MQTT broker), Jaeger, Prometheus, Grafana, and the MQTT web dashboard. Wait about 10 seconds, then verify they are up:

```bash
docker ps
```

## 3. Apply database migrations

```bash
make migrate-up
```

Expected output:

```
1/u init_schema (123ms)
```

## 4. Run the application

```bash
make run
```

Expected output:

```
{"level":"info","msg":"starting http server","addr":"0.0.0.0:8080"}
{"level":"info","msg":"connected to mqtt broker"}
```

## 5. Verify the API

Open a second terminal:

```bash
curl http://localhost:8080/health/live
# {"status":"alive"}

curl http://localhost:8080/health/ready
# {"status":"ready"}

curl http://localhost:8080/api/v1/
# {"message":"Plant Monitoring API v1"}
```

## 6. Open monitoring tools

| Tool | URL | Credentials |
|---|---|---|
| Prometheus | http://localhost:9091 | — |
| Jaeger | http://localhost:16686 | — |
| Grafana | http://localhost:3000 | admin / admin |
| MQTT Dashboard | http://localhost:8888 | — |

Raw Prometheus metrics are also available at `http://localhost:9090/metrics`.

## Testing MQTT ingestion

Install a MQTT client (`brew install mosquitto` on macOS, `apt install mosquitto-clients` on Ubuntu), then publish a test sensor reading:

```bash
mosquitto_pub -h localhost -p 1883 -t "sensors/550e8400-e29b-41d4-a716-446655440000" -m '{
  "plant_id": "550e8400-e29b-41d4-a716-446655440000",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440001",
  "type": "soil_moisture",
  "value": 45.0,
  "unit": "percent",
  "recorded_at": "2026-05-16T18:30:00Z",
  "metadata": {
    "device_id": "esp32-test-001",
    "firmware_version": "test"
  }
}'
```

The application log and the MQTT Dashboard at `http://localhost:8888` should reflect the received message.

## Stopping everything

```bash
# Ctrl+C to stop the application, then:
make docker-down
```

Or tear down in one step:

```bash
make dev-down   # kills app processes + stops Docker services
```

## Troubleshooting

**Port already in use**

Edit `configs/config.yaml` to change application ports, or `docker/docker-compose.yml` for Docker service ports, then restart.

**Database connection error**

```bash
make docker-down
docker volume rm plant-monitoring_postgres_data
make docker-up
make migrate-up
```

**MQTT broker not reachable**

```bash
docker logs plant-monitoring-mosquitto
docker restart plant-monitoring-mosquitto
```

## Next steps

- [Configuration](configuration.md) — adjust ports, credentials, and feature flags
- [Development](development.md) — add repositories, handlers, and AI adapters
- [Architecture](../ARCHITECTURE.md) — understand layer responsibilities and data flows
