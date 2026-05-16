package sensor

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	appAlert "github.com/lditzel94/plant-monitoring/internal/application/alert"
	"github.com/lditzel94/plant-monitoring/internal/domain/sensor"
)

// IngestionHandler processes incoming sensor messages from MQTT
type IngestionHandler struct {
	service   *Service
	evaluator *appAlert.Evaluator
}

func NewIngestionHandler(service *Service, evaluator *appAlert.Evaluator) *IngestionHandler {
	return &IngestionHandler{service: service, evaluator: evaluator}
}

// Handle processes an incoming sensor message. Returns an error if either
// persisting the reading or evaluating alert rules fails.
func (h *IngestionHandler) Handle(ctx context.Context, message *sensor.IncomingMessage) error {
	var payload SensorPayload
	if err := json.Unmarshal(message.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	if payload.PlantID == "" || payload.SensorID == "" {
		return fmt.Errorf("missing required fields: plant_id or sensor_id")
	}
	if err := payload.validateTopic(message.Topic); err != nil {
		return err
	}

	req, err := payload.toRecordReadingRequest()
	if err != nil {
		return err
	}

	reading, err := h.service.RecordReading(ctx, &RecordReadingRequest{
		PlantID:      req.PlantID,
		SensorID:     req.SensorID,
		Temperature:  req.Temperature,
		Humidity:     req.Humidity,
		LightLevel:   req.LightLevel,
		SoilMoisture: req.SoilMoisture,
		SoilPH:       req.SoilPH,
		Metadata:     req.Metadata,
	})
	if err != nil {
		return fmt.Errorf("record reading: %w", err)
	}

	if err := h.evaluator.EvaluateReading(ctx, reading); err != nil {
		return fmt.Errorf("evaluate reading: %w", err)
	}

	return nil
}

// SensorPayload represents the expected MQTT message structure
type SensorPayload struct {
	PlantID      string            `json:"plant_id"`
	SensorID     string            `json:"sensor_id"`
	Type         sensor.SensorType `json:"type"`
	Value        *float64          `json:"value"`
	Unit         string            `json:"unit,omitempty"`
	RecordedAt   string            `json:"recorded_at,omitempty"`
	Temperature  *float64          `json:"temperature,omitempty"`
	Humidity     *float64          `json:"humidity,omitempty"`
	LightLevel   *float64          `json:"light_level,omitempty"`
	SoilMoisture *float64          `json:"soil_moisture,omitempty"`
	SoilPH       *float64          `json:"soil_ph,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

func (p SensorPayload) validateTopic(topic string) error {
	const prefix = "sensors/"
	if !strings.HasPrefix(topic, prefix) {
		return fmt.Errorf("invalid topic %q: expected sensors/{plant_id}", topic)
	}
	topicPlantID := strings.TrimPrefix(topic, prefix)
	if topicPlantID == "" || strings.Contains(topicPlantID, "/") {
		return fmt.Errorf("invalid topic %q: expected sensors/{plant_id}", topic)
	}
	if topicPlantID != p.PlantID {
		return fmt.Errorf("topic plant_id %q does not match payload plant_id %q", topicPlantID, p.PlantID)
	}
	return nil
}

func (p SensorPayload) toRecordReadingRequest() (*RecordReadingRequest, error) {
	req := &RecordReadingRequest{
		PlantID:      p.PlantID,
		SensorID:     p.SensorID,
		Temperature:  p.Temperature,
		Humidity:     p.Humidity,
		LightLevel:   p.LightLevel,
		SoilMoisture: p.SoilMoisture,
		SoilPH:       p.SoilPH,
		Metadata:     copyMetadata(p.Metadata),
	}

	if p.Type == "" || p.Value == nil {
		return nil, fmt.Errorf("missing measurement fields: type and value are required")
	}
	if p.Unit == "" {
		return nil, fmt.Errorf("missing measurement field: unit is required")
	}

	if countMetrics(req) > 0 {
		return nil, fmt.Errorf("ambiguous measurement: use type and value, not metric field names")
	}

	switch p.Type {
	case sensor.SensorTypeTemperature:
		if err := validateUnit(p.Unit, "celsius", p.Type); err != nil {
			return nil, err
		}
		if err := validateRange(*p.Value, -10, 60, p.Type); err != nil {
			return nil, err
		}
		req.Temperature = p.Value
	case sensor.SensorTypeHumidity:
		if err := validateUnit(p.Unit, "percent", p.Type); err != nil {
			return nil, err
		}
		if err := validateRange(*p.Value, 0, 100, p.Type); err != nil {
			return nil, err
		}
		req.Humidity = p.Value
	case sensor.SensorTypeLight:
		if err := validateUnit(p.Unit, "lux", p.Type); err != nil {
			return nil, err
		}
		if err := validateRange(*p.Value, 0, 200000, p.Type); err != nil {
			return nil, err
		}
		req.LightLevel = p.Value
	case sensor.SensorTypeSoilMoisture:
		if err := validateUnit(p.Unit, "percent", p.Type); err != nil {
			return nil, err
		}
		if err := validateRange(*p.Value, 0, 100, p.Type); err != nil {
			return nil, err
		}
		req.SoilMoisture = p.Value
	case sensor.SensorTypeSoilPH:
		if err := validateUnit(p.Unit, "ph", p.Type); err != nil {
			return nil, err
		}
		if err := validateRange(*p.Value, 0, 14, p.Type); err != nil {
			return nil, err
		}
		req.SoilPH = p.Value
	default:
		return nil, fmt.Errorf("unsupported measurement type: %s", p.Type)
	}

	req.Metadata["measurement_type"] = string(p.Type)
	req.Metadata["measurement_value"] = strconv.FormatFloat(*p.Value, 'f', -1, 64)
	req.Metadata["unit"] = p.Unit
	if p.RecordedAt != "" {
		req.Metadata["recorded_at"] = p.RecordedAt
	}

	return req, nil
}

func validateUnit(actual string, expected string, measurementType sensor.SensorType) error {
	if actual != expected {
		return fmt.Errorf("invalid unit %q for measurement type %q: expected %q", actual, measurementType, expected)
	}
	return nil
}

func validateRange(value, min, max float64, measurementType sensor.SensorType) error {
	if value < min || value > max {
		return fmt.Errorf("invalid value %v for measurement type %q: expected range %v to %v", value, measurementType, min, max)
	}
	return nil
}

func copyMetadata(metadata map[string]string) map[string]string {
	copied := make(map[string]string, len(metadata)+4)
	for key, value := range metadata {
		copied[key] = value
	}
	return copied
}

func countMetrics(req *RecordReadingRequest) int {
	count := 0
	if req.Temperature != nil {
		count++
	}
	if req.Humidity != nil {
		count++
	}
	if req.LightLevel != nil {
		count++
	}
	if req.SoilMoisture != nil {
		count++
	}
	if req.SoilPH != nil {
		count++
	}
	return count
}
