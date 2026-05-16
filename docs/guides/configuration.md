# Configuration

Configuration is loaded in this order of precedence (highest wins):

1. Environment variables
2. `configs/config.yaml`
3. Built-in defaults

## Environment variable format

All environment variables use an `APP_` prefix, with nested keys joined by `_`:

```bash
APP_DATABASE_HOST=localhost
APP_DATABASE_PASSWORD=secret
APP_HTTP_PORT=9000
APP_OBSERVABILITY_LOGGING_LEVEL=info
```

## Config file reference

The full `configs/config.yaml` with all available keys:

### `app`

```yaml
app:
  name: plant-monitoring
  environment: development   # development | staging | production
  version: 0.1.0
  debug: true
```

### `database`

```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  database: plant_monitoring
  sslmode: disable           # disable | require | verify-full
  maxopenconns: 25
  maxidleconns: 5
  connmaxlifetime: 15m
  migrationspath: ./migrations
```

### `mqtt`

```yaml
mqtt:
  brokerurl: tcp://localhost:1883
  clientid: plant-monitoring
  username: ""
  password: ""
  qos: 1                     # 0 | 1 | 2
  topics:
    - sensors/#              # wildcard: subscribes to all sensor subtopics
  retained: false
  keepalive: 60s
  connecttimeout: 10s
```

### `http`

```yaml
http:
  host: 0.0.0.0
  port: 8080
  readtimeout: 10s
  writetimeout: 10s
  idletimeout: 60s
  shutdowntimeout: 30s       # graceful shutdown window
  corsenabled: true
  corsorigins:
    - "*"                    # restrict in production
```

### `observability`

```yaml
observability:
  logging:
    level: debug             # debug | info | warn | error
    format: console          # console (dev) | json (production)
    output: stdout
  metrics:
    enabled: true
    port: 9090               # Prometheus scrape port
    path: /metrics
    namespace: plant_monitoring
  tracing:
    enabled: false
    provider: jaeger
    endpoint: http://localhost:14268/api/traces
    samplerate: 0.1          # fraction of traces to export (0.0–1.0)
    servicename: plant-monitoring
```

### `llm`

```yaml
llm:
  provider: openai           # openai | anthropic | custom
  apikey: ${LLM_API_KEY}     # set via environment variable, never hardcode
  modelname: gpt-4
  maxtokens: 2000
  temperature: 0.7
  timeout: 60s
```

### `vision`

```yaml
vision:
  provider: openai           # openai | google | custom
  apikey: ${VISION_API_KEY}  # set via environment variable, never hardcode
  endpoint: ""               # override for custom providers
  timeout: 60s
```

## Secrets

Never put secrets (API keys, database passwords) directly in `configs/config.yaml`. Use environment variables:

```bash
export APP_DATABASE_PASSWORD=your-db-password
export LLM_API_KEY=sk-...
export VISION_API_KEY=sk-...
```

In production, inject these from your secrets manager (AWS Secrets Manager, Vault, etc.) into the process environment before startup.
