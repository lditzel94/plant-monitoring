package sensor

import (
	"context"
)

// Repository defines the interface for sensor reading persistence
// Optimized for time-series data storage and retrieval
type Repository interface {
	// Store stores a new sensor reading
	Store(ctx context.Context, reading *Reading) error

	// StoreBatch stores multiple readings efficiently
	StoreBatch(ctx context.Context, readings []*Reading) error

	// GetLatest retrieves the latest reading for a plant
	GetLatest(ctx context.Context, plantID string) (*Reading, error)

	// Query retrieves readings based on time-series query parameters
	Query(ctx context.Context, query TimeSeriesQuery) ([]*Reading, error)

	// QueryAggregated retrieves aggregated readings over time intervals
	QueryAggregated(ctx context.Context, query TimeSeriesQuery) ([]*AggregatedReading, error)

	// DeleteOldReadings deletes readings older than the specified duration
	// Used for data retention policies
	DeleteOldReadings(ctx context.Context, olderThan int64) error
}

// SensorRepository defines the interface for sensor device persistence
type SensorRepository interface {
	// Create creates a new sensor
	Create(ctx context.Context, sensor *Sensor) error

	// GetByID retrieves a sensor by its ID
	GetByID(ctx context.Context, id string) (*Sensor, error)

	// GetByPlantID retrieves all sensors for a plant
	GetByPlantID(ctx context.Context, plantID string) ([]*Sensor, error)

	// GetByDeviceID retrieves a sensor by its device ID
	GetByDeviceID(ctx context.Context, deviceID string) (*Sensor, error)

	// Update updates an existing sensor
	Update(ctx context.Context, sensor *Sensor) error

	// UpdateLastReading updates the last reading timestamp
	UpdateLastReading(ctx context.Context, sensorID string) error

	// Delete deletes a sensor by ID
	Delete(ctx context.Context, id string) error
}

