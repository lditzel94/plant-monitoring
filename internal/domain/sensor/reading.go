package sensor

import (
	"time"
)

// Reading represents a single sensor reading from an IoT device
type Reading struct {
	ID          string
	PlantID     string
	SensorID    string
	Timestamp   time.Time
	Temperature *float64 // Celsius
	Humidity    *float64 // Percentage
	LightLevel  *float64 // Lux
	SoilMoisture *float64 // Percentage
	SoilPH      *float64
	Metadata    map[string]string
}

// SensorType represents the type of sensor
type SensorType string

const (
	SensorTypeTemperature SensorType = "temperature"
	SensorTypeHumidity    SensorType = "humidity"
	SensorTypeLight       SensorType = "light"
	SensorTypeSoilMoisture SensorType = "soil_moisture"
	SensorTypeSoilPH      SensorType = "soil_ph"
)

// Sensor represents a physical sensor device
type Sensor struct {
	ID          string
	PlantID     string
	Type        SensorType
	DeviceID    string
	Location    string
	IsActive    bool
	LastReadingAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TimeSeriesQuery defines parameters for querying time-series data
type TimeSeriesQuery struct {
	PlantID   string
	SensorID  *string
	StartTime time.Time
	EndTime   time.Time
	Interval  *time.Duration // For aggregation
	Limit     int
}

// AggregatedReading represents aggregated sensor data over a time interval
type AggregatedReading struct {
	PlantID     string
	Timestamp   time.Time
	AvgTemperature *float64
	MinTemperature *float64
	MaxTemperature *float64
	AvgHumidity    *float64
	AvgLightLevel  *float64
	AvgSoilMoisture *float64
	ReadingCount   int
}

