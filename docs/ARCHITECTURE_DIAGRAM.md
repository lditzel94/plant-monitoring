# Architecture Diagram

This diagram shows the end-to-end plant monitoring system: ESP32-based sensor
controllers publish readings over MQTT, the backend ingests and stores them,
and dashboards consume plant state through HTTP, metrics, and MQTT views.

For the firmware-facing MQTT topic and payload contract, see
[ESP32 MQTT Message Contract](ESP32_MQTT_CONTRACT.md).

```mermaid
flowchart LR
    subgraph Field["Plant Environment"]
        Plant["Plant"]
        Sensors["Sensors<br/>temperature<br/>humidity<br/>light<br/>soil moisture<br/>soil pH"]
        ESP32["ESP32 Controller<br/>Wi-Fi MQTT client"]

        Plant --> Sensors
        Sensors --> ESP32
    end

    subgraph Messaging["MQTT Messaging"]
        Broker["Mosquitto MQTT Broker<br/>tcp://localhost:1883<br/>ws://localhost:8083"]
        MQTTDashboard["MQTT Custom Dashboard<br/>http://localhost:8888<br/>subscribes to sensors/#"]
    end

    subgraph Backend["Plant Monitoring Backend"]
        MQTTClient["MQTT Adapter<br/>subscribes to sensors/#"]
        Ingestion["Sensor Ingestion Handler"]
        Services["Application Services<br/>plants, sensors, alerts,<br/>care, health"]
        HTTPAPI["REST API<br/>http://localhost:8080"]
        Metrics["Metrics Endpoint<br/>http://localhost:9090/metrics"]
        Docs["OpenAPI + AsyncAPI Docs<br/>/docs<br/>/asyncapi"]
    end

    subgraph Data["Persistence"]
        Postgres["PostgreSQL 17<br/>plant_monitoring<br/>localhost:5432"]
    end

    subgraph Observability["Observability"]
        Prometheus["Prometheus<br/>http://localhost:9091"]
        Grafana["Grafana<br/>http://localhost:3000"]
        Jaeger["Jaeger<br/>http://localhost:16686"]
    end

    subgraph Clients["Client Applications"]
        Mobile["Mobile Application Dashboard"]
        Operators["Developer / Operator"]
    end

    ESP32 -->|"MQTT publish<br/>topic: sensors/{plantId}<br/>one type/value payload"| Broker
    Broker -->|"MQTT subscribe<br/>sensors/#"| MQTTClient
    Broker -->|"WebSocket MQTT<br/>sensors/#"| MQTTDashboard

    MQTTClient --> Ingestion
    Ingestion --> Services
    Services --> Postgres
    Services -->|"alert evaluation"| Services

    Mobile -->|"HTTPS / REST<br/>plants, readings, care,<br/>health, alerts"| HTTPAPI
    HTTPAPI --> Services
    Operators --> Docs
    Operators --> MQTTDashboard

    Metrics --> Prometheus
    Prometheus --> Grafana
    Backend -. "traces when enabled" .-> Jaeger
```

## Primary Runtime Flow

```mermaid
sequenceDiagram
    participant ESP32 as ESP32 Controller
    participant MQTT as Mosquitto Broker
    participant Backend as Plant Monitoring Backend
    participant DB as PostgreSQL
    participant Mobile as Mobile Dashboard

    ESP32->>MQTT: Publish one measured type/value to sensors/{plantId}
    MQTT-->>Backend: Deliver message from sensors/#
    Backend->>Backend: Validate plant_id, sensor_id, type, value, and unit
    Backend->>DB: Store value in the matching reading column
    Backend->>Backend: Evaluate alert rules and health signals
    Mobile->>Backend: Request latest plant status/readings over REST
    Backend->>DB: Query plants, readings, alerts, and care data
    Backend-->>Mobile: Return dashboard data as JSON
```

## Local Development Services

| Component | Local URL / Port | Role |
|---|---|---|
| Plant Monitoring API | `http://localhost:8080` | REST API for plant, care, alert, health, and sensor workflows |
| Metrics endpoint | `http://localhost:9090/metrics` | Prometheus-format backend metrics |
| Mosquitto MQTT | `tcp://localhost:1883` | MQTT broker for ESP32 sensor publishing |
| Mosquitto WebSocket | `ws://localhost:8083` | Browser MQTT connection used by the custom dashboard |
| MQTT Custom Dashboard | `http://localhost:8888` | Live MQTT message viewer subscribed to `sensors/#` |
| PostgreSQL | `localhost:5432` | Persistent application database |
| Prometheus | `http://localhost:9091` | Metrics collection |
| Grafana | `http://localhost:3000` | Metrics dashboards |
| Jaeger | `http://localhost:16686` | Distributed tracing UI |

## MQTT Sensor Payload

The backend MQTT ingestion handler expects one measured value per message on
topics under `sensors/#`:

```json
{
  "plant_id": "550e8400-e29b-41d4-a716-446655440001",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002",
  "type": "soil_moisture",
  "value": 43.8,
  "unit": "percent",
  "recorded_at": "2026-05-16T18:30:00Z",
  "metadata": {
    "device_id": "esp32-greenhouse-001",
    "firmware_version": "1.2.3",
    "battery_level_pct": "85"
  }
}
```

For local testing, publish messages with:

```bash
make mqtt-publish COUNT=5
```
