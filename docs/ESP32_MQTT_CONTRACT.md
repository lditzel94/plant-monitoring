# ESP32 MQTT Message Contract

This is the firmware handoff contract for ESP32 controllers. Each MQTT message
represents one measured sensor value for one plant.

The important rule is: the backend must know what was measured and the numeric
value that was measured. Do not send only `plant_id`.

## Broker

| Environment | Protocol | Host | Port | Auth |
|---|---|---|---|---|
| Local development | MQTT over TCP | `localhost` | `1883` | Anonymous |
| Local dashboard only | MQTT over WebSocket | `localhost` | `8083` | Anonymous |

Production host, TLS, username, and password are deployment-specific and should
be provided separately. Local Mosquitto allows anonymous connections for
development.

## Topic

Publish readings to:

```text
sensors/{plant_id}
```

Example:

```text
sensors/550e8400-e29b-41d4-a716-446655440001
```

Rules:

- `plant_id` in the topic must match `plant_id` in the JSON payload.
- The backend subscribes to `sensors/#`.
- Use one topic per plant.
- Send one measured value per message.

## Payload

Required shape:

```json
{
  "plant_id": "550e8400-e29b-41d4-a716-446655440001",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002",
  "type": "soil_moisture",
  "value": 41.5,
  "unit": "percent",
  "recorded_at": "2026-05-16T18:30:00Z",
  "metadata": {
    "device_id": "esp32-greenhouse-001",
    "firmware_version": "1.2.3",
    "battery_level_pct": "85",
    "rssi_dbm": "-62"
  }
}
```

## Fields

| Field | Required | Type | Meaning |
|---|---:|---|---|
| `plant_id` | Yes | string UUID | Backend plant ID. Also appears in the topic. |
| `sensor_id` | Yes | string UUID | Backend sensor ID for this physical sensor. |
| `type` | Yes | string enum | What this reading measures. See allowed values below. |
| `value` | Yes | number | Measured numeric value. Must not be a string. |
| `unit` | Yes | string enum | Unit for `value`. Must match the measurement type. |
| `recorded_at` | Recommended | RFC3339 timestamp | Time when ESP32 sampled the value. |
| `metadata` | Optional | object string map | Diagnostics and hardware context. |

## Measurement Types

| `type` | Required `unit` | Expected range | Meaning |
|---|---|---:|---|
| `temperature` | `celsius` | roughly `-10` to `60` | Ambient temperature near the plant. |
| `humidity` | `percent` | `0` to `100` | Ambient relative humidity. |
| `light` | `lux` | `0` to `200000` | Light intensity. |
| `soil_moisture` | `percent` | `0` to `100` | Soil moisture percentage. |
| `soil_ph` | `ph` | `0` to `14` | Soil pH level. |

The backend stores each reading into the corresponding database column:

| MQTT `type` | Stored column |
|---|---|
| `temperature` | `sensor_readings.temperature` |
| `humidity` | `sensor_readings.humidity` |
| `light` | `sensor_readings.light_level` |
| `soil_moisture` | `sensor_readings.soil_moisture` |
| `soil_ph` | `sensor_readings.soil_ph` |

## Sensor Identity

`sensor_id` must be the backend sensor UUID. It is not the ESP32 MAC address,
serial number, or hardware label.

Use `metadata.device_id` for the ESP32 hardware identifier:

```json
{
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002",
  "metadata": {
    "device_id": "esp32-greenhouse-001"
  }
}
```

Before a reading can be processed successfully:

1. The plant must exist in the backend.
2. The sensor must exist in the backend.
3. The sensor must be active.
4. The sensor must belong to the plant being reported.

If registration is missing, the backend will receive the MQTT message but fail
processing with an error such as `sensor not found`.

## MQTT Settings

| Setting | Required value |
|---|---|
| QoS | `1` preferred |
| Retain | `false` |
| Payload encoding | UTF-8 JSON |
| Content type | `application/json`, if supported by the MQTT library |
| Client ID | Stable and unique per ESP32, for example `esp32-{device_id}` |
| Keep alive | `60s` recommended |
| Clean session | `true` for simple telemetry publishing |

QoS `1` means at-least-once delivery. Firmware may retry, so duplicate
messages are possible.

## Metadata

Recommended metadata keys:

| Key | Example | Notes |
|---|---|---|
| `device_id` | `esp32-greenhouse-001` | Stable ESP32 hardware identifier. |
| `firmware_version` | `1.2.3` | Firmware build/version. |
| `battery_level_pct` | `85` | Battery percentage as a string. |
| `rssi_dbm` | `-62` | Wi-Fi signal strength. |
| `sample_sequence` | `1024` | Monotonic counter for diagnostics. |

All metadata values should be strings.

## Valid Examples

Temperature:

```json
{
  "plant_id": "550e8400-e29b-41d4-a716-446655440001",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002",
  "type": "temperature",
  "value": 22.4,
  "unit": "celsius",
  "recorded_at": "2026-05-16T18:30:00Z",
  "metadata": {
    "device_id": "esp32-greenhouse-001",
    "firmware_version": "1.2.3"
  }
}
```

Soil moisture:

```json
{
  "plant_id": "550e8400-e29b-41d4-a716-446655440001",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002",
  "type": "soil_moisture",
  "value": 41.5,
  "unit": "percent",
  "recorded_at": "2026-05-16T18:31:00Z",
  "metadata": {
    "device_id": "esp32-greenhouse-001"
  }
}
```

## Invalid Examples

Missing measurement type and value:

```json
{
  "plant_id": "550e8400-e29b-41d4-a716-446655440001",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002"
}
```

Value sent as a string:

```json
{
  "plant_id": "550e8400-e29b-41d4-a716-446655440001",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002",
  "type": "temperature",
  "value": "22.4",
  "unit": "celsius"
}
```

Ambiguous multi-metric payload:

```json
{
  "plant_id": "550e8400-e29b-41d4-a716-446655440001",
  "sensor_id": "550e8400-e29b-41d4-a716-446655440002",
  "temperature": 22.4,
  "humidity": 61.2
}
```

## Publish Cadence

| Scenario | Cadence |
|---|---|
| Normal monitoring | Every `30s` to `5m`, depending on power constraints |
| Battery-powered ESP32 | Every `5m` to `15m` |
| Debugging | Every `1s` to `5s` for short sessions only |

If the ESP32 measures multiple values at the same time, publish one MQTT
message per measurement type. For example, send one `temperature` message, then
one `humidity` message, then one `soil_moisture` message.

## Local Test Commands

Publish one generated message:

```bash
make mqtt-publish COUNT=1
```

Publish one soil moisture value:

```bash
go run cmd/mqtt-publisher/main.go -type soil_moisture -value 41.5 -count 1
```

Publish rotating measurement types continuously:

```bash
go run cmd/mqtt-publisher/main.go -count 0 -interval 2s
```

Watch messages in the custom dashboard:

```text
http://localhost:8888
```

Keep the dashboard topic filter set to:

```text
sensors/#
```

## ESP32 Checklist

- Connect to the MQTT broker over TCP.
- Use a stable unique MQTT client ID.
- Publish to `sensors/{plant_id}`.
- Include `plant_id`, `sensor_id`, `type`, `value`, and `unit`.
- Send numeric readings as JSON numbers.
- Send one measurement per MQTT message.
- Use `recorded_at` in UTC RFC3339 when device time is available.
- Set retain to `false`.
- Prefer QoS `1`.
- Include hardware diagnostics in `metadata`.
- Reconnect with backoff when Wi-Fi or MQTT drops.
- Avoid dumping large offline backlogs without coordination.
