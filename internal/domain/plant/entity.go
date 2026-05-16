package plant

import (
	"time"
)

// Plant represents an individual plant instance being monitored
type Plant struct {
	ID          string
	SpeciesID   string
	Name        string
	Location    string
	AcquiredAt  time.Time
	Status      Status
	Metadata    map[string]string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Status represents the current state of a plant
type Status string

const (
	StatusHealthy      Status = "healthy"
	StatusNeedscare    Status = "needs_care"
	StatusCritical     Status = "critical"
	StatusDormant      Status = "dormant"
	StatusDeceased     Status = "deceased"
)

// IsValid checks if the plant status is valid
func (s Status) IsValid() bool {
	switch s {
	case StatusHealthy, StatusNeedscare, StatusCritical, StatusDormant, StatusDeceased:
		return true
	default:
		return false
	}
}

// PlantSpecies represents metadata about a plant species
type PlantSpecies struct {
	ID                  string
	ScientificName      string
	CommonNames         []string
	CareInstructions    CareInstructions
	OptimalConditions   OptimalConditions
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// CareInstructions contains care guidance for a species
type CareInstructions struct {
	WateringFrequency   string // e.g., "every 2-3 days"
	LightRequirement    string // e.g., "bright indirect light"
	HumidityRange       string // e.g., "40-60%"
	TemperatureRange    string // e.g., "18-24°C"
	FertilizingSchedule string // e.g., "monthly during growing season"
	PruningNotes        string
	CommonIssues        []string
}

// OptimalConditions defines ideal sensor ranges
type OptimalConditions struct {
	MinTemperature float64 // Celsius
	MaxTemperature float64
	MinHumidity    float64 // Percentage
	MaxHumidity    float64
	MinLightLevel  float64 // Lux
	MaxLightLevel  float64
	MinSoilMoisture float64 // Percentage
	MaxSoilMoisture float64
}

