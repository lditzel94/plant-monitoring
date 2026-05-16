package care

import (
	"time"
)

// Event represents a care action performed on a plant
type Event struct {
	ID          string
	PlantID     string
	Type        EventType
	PerformedAt time.Time
	PerformedBy string // User ID or system identifier
	Notes       string
	Amount      *Amount // Optional quantity (e.g., water volume, fertilizer amount)
	Metadata    map[string]string
	CreatedAt   time.Time
}

// EventType represents the type of care event
type EventType string

const (
	EventTypeWatering    EventType = "watering"
	EventTypeFertilizing EventType = "fertilizing"
	EventTypePruning     EventType = "pruning"
	EventTypeRepotting   EventType = "repotting"
	EventTypeCleaning    EventType = "cleaning"
	EventTypeMisting     EventType = "misting"
	EventTypeTreatment   EventType = "treatment" // Pest/disease treatment
	EventTypeOther       EventType = "other"
)

// Amount represents a measured quantity with units
type Amount struct {
	Value float64
	Unit  string // e.g., "ml", "g", "cups"
}

// Schedule represents a recurring care schedule for a plant
type Schedule struct {
	ID          string
	PlantID     string
	EventType   EventType
	Frequency   Frequency
	Amount      *Amount
	IsActive    bool
	NextDueAt   *time.Time
	LastDoneAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Frequency represents how often a care event should occur
type Frequency struct {
	Interval int    // Number of units
	Unit     string // "days", "weeks", "months"
}

