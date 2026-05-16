package care

import (
	"context"
	"time"
)

// Repository defines the interface for care event persistence
type Repository interface {
	// Create creates a new care event
	Create(ctx context.Context, event *Event) error

	// GetByID retrieves a care event by its ID
	GetByID(ctx context.Context, id string) (*Event, error)

	// GetByPlantID retrieves all care events for a plant
	GetByPlantID(ctx context.Context, plantID string, filter EventFilter) ([]*Event, error)

	// GetRecent retrieves recent care events across all plants
	GetRecent(ctx context.Context, limit int) ([]*Event, error)

	// Delete deletes a care event by ID
	Delete(ctx context.Context, id string) error
}

// ScheduleRepository defines the interface for care schedule persistence
type ScheduleRepository interface {
	// Create creates a new care schedule
	Create(ctx context.Context, schedule *Schedule) error

	// GetByID retrieves a schedule by its ID
	GetByID(ctx context.Context, id string) (*Schedule, error)

	// GetByPlantID retrieves all schedules for a plant
	GetByPlantID(ctx context.Context, plantID string) ([]*Schedule, error)

	// GetDue retrieves all schedules that are due for action
	GetDue(ctx context.Context, before time.Time) ([]*Schedule, error)

	// Update updates an existing schedule
	Update(ctx context.Context, schedule *Schedule) error

	// Delete deletes a schedule by ID
	Delete(ctx context.Context, id string) error
}

// EventFilter defines filtering options for care events
type EventFilter struct {
	EventType *EventType
	StartDate *time.Time
	EndDate   *time.Time
	Limit     int
	Offset    int
}

