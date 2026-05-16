package sensor

import (
	"context"
	"fmt"

	"github.com/lditzel94/plant-monitoring/internal/domain/sensor"
	"github.com/lditzel94/plant-monitoring/pkg/clock"
	"github.com/lditzel94/plant-monitoring/pkg/uuid"
)

// Service provides business logic for sensor data management
type Service struct {
	readingRepo sensor.Repository
	sensorRepo  sensor.SensorRepository
	uuidGen     uuid.Generator
	clock       clock.Clock
}

// NewService creates a new sensor service
func NewService(
	readingRepo sensor.Repository,
	sensorRepo sensor.SensorRepository,
	uuidGen uuid.Generator,
	clk clock.Clock,
) *Service {
	return &Service{
		readingRepo: readingRepo,
		sensorRepo:  sensorRepo,
		uuidGen:     uuidGen,
		clock:       clk,
	}
}

// RegisterSensorRequest represents a request to register a new sensor
type RegisterSensorRequest struct {
	PlantID  string
	Type     sensor.SensorType
	DeviceID string
	Location string
}

// RegisterSensor registers a new sensor device
func (s *Service) RegisterSensor(ctx context.Context, req *RegisterSensorRequest) (*sensor.Sensor, error) {
	now := s.clock.Now()
	sen := &sensor.Sensor{
		ID:        s.uuidGen.Generate(),
		PlantID:   req.PlantID,
		Type:      req.Type,
		DeviceID:  req.DeviceID,
		Location:  req.Location,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.sensorRepo.Create(ctx, sen); err != nil {
		return nil, fmt.Errorf("create sensor: %w", err)
	}

	return sen, nil
}

// RecordReadingRequest represents a request to record sensor data
type RecordReadingRequest struct {
	PlantID      string
	SensorID     string
	Temperature  *float64
	Humidity     *float64
	LightLevel   *float64
	SoilMoisture *float64
	SoilPH       *float64
	Metadata     map[string]string
}

// RecordReading stores a new sensor reading
func (s *Service) RecordReading(ctx context.Context, req *RecordReadingRequest) (*sensor.Reading, error) {
	// Validate sensor exists and is active
	sen, err := s.sensorRepo.GetByID(ctx, req.SensorID)
	if err != nil {
		return nil, fmt.Errorf("get sensor: %w", err)
	}
	if sen == nil {
		return nil, fmt.Errorf("sensor not found: %s", req.SensorID)
	}
	if !sen.IsActive {
		return nil, fmt.Errorf("sensor is inactive: %s", req.SensorID)
	}
	if sen.PlantID != req.PlantID {
		return nil, fmt.Errorf("sensor %s does not belong to plant %s", req.SensorID, req.PlantID)
	}
	if err := validateSensorType(sen.Type, req); err != nil {
		return nil, err
	}

	reading := &sensor.Reading{
		ID:           s.uuidGen.Generate(),
		PlantID:      req.PlantID,
		SensorID:     req.SensorID,
		Timestamp:    s.clock.Now(),
		Temperature:  req.Temperature,
		Humidity:     req.Humidity,
		LightLevel:   req.LightLevel,
		SoilMoisture: req.SoilMoisture,
		SoilPH:       req.SoilPH,
		Metadata:     req.Metadata,
	}

	if err := s.readingRepo.Store(ctx, reading); err != nil {
		return nil, fmt.Errorf("store reading: %w", err)
	}

	// Update sensor last reading timestamp
	if err := s.sensorRepo.UpdateLastReading(ctx, req.SensorID); err != nil {
		return nil, fmt.Errorf("update sensor last reading: %w", err)
	}

	return reading, nil
}

func validateSensorType(sensorType sensor.SensorType, req *RecordReadingRequest) error {
	switch sensorType {
	case sensor.SensorTypeTemperature:
		return requireOnlyMetric(sensorType, req.Temperature, req)
	case sensor.SensorTypeHumidity:
		return requireOnlyMetric(sensorType, req.Humidity, req)
	case sensor.SensorTypeLight:
		return requireOnlyMetric(sensorType, req.LightLevel, req)
	case sensor.SensorTypeSoilMoisture:
		return requireOnlyMetric(sensorType, req.SoilMoisture, req)
	case sensor.SensorTypeSoilPH:
		return requireOnlyMetric(sensorType, req.SoilPH, req)
	default:
		return fmt.Errorf("unsupported sensor type: %s", sensorType)
	}
}

func requireOnlyMetric(sensorType sensor.SensorType, value *float64, req *RecordReadingRequest) error {
	if value == nil {
		return fmt.Errorf("measurement type does not match sensor type: %s", sensorType)
	}
	if metricCount(req) != 1 {
		return fmt.Errorf("exactly one measurement value is required")
	}
	return nil
}

func metricCount(req *RecordReadingRequest) int {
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

// GetLatestReading retrieves the most recent reading for a plant
func (s *Service) GetLatestReading(ctx context.Context, plantID string) (*sensor.Reading, error) {
	reading, err := s.readingRepo.GetLatest(ctx, plantID)
	if err != nil {
		return nil, fmt.Errorf("get latest reading: %w", err)
	}
	return reading, nil
}

// QueryReadings retrieves sensor readings based on query parameters
func (s *Service) QueryReadings(ctx context.Context, query sensor.TimeSeriesQuery) ([]*sensor.Reading, error) {
	readings, err := s.readingRepo.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query readings: %w", err)
	}
	return readings, nil
}

// QueryAggregatedReadings retrieves aggregated sensor data
func (s *Service) QueryAggregatedReadings(ctx context.Context, query sensor.TimeSeriesQuery) ([]*sensor.AggregatedReading, error) {
	readings, err := s.readingRepo.QueryAggregated(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query aggregated readings: %w", err)
	}
	return readings, nil
}

// GetSensorsByPlant retrieves all sensors for a plant
func (s *Service) GetSensorsByPlant(ctx context.Context, plantID string) ([]*sensor.Sensor, error) {
	sensors, err := s.sensorRepo.GetByPlantID(ctx, plantID)
	if err != nil {
		return nil, fmt.Errorf("get sensors by plant: %w", err)
	}
	return sensors, nil
}
