package alert

import (
	"context"
	"time"
)

// Repository defines the interface for alert persistence
type Repository interface {
	// Create creates a new alert
	Create(ctx context.Context, alert *Alert) error

	// GetByID retrieves an alert by its ID
	GetByID(ctx context.Context, id string) (*Alert, error)

	// GetByPlantID retrieves alerts for a specific plant
	GetByPlantID(ctx context.Context, plantID string, filter AlertFilter) ([]*Alert, error)

	// GetActive retrieves all active alerts
	GetActive(ctx context.Context) ([]*Alert, error)

	// Update updates an existing alert
	Update(ctx context.Context, alert *Alert) error

	// Resolve marks an alert as resolved
	Resolve(ctx context.Context, id string) error

	// Dismiss marks an alert as dismissed
	Dismiss(ctx context.Context, id string) error
}

// RuleRepository defines the interface for alert rule persistence
type RuleRepository interface {
	// Create creates a new alert rule
	Create(ctx context.Context, rule *Rule) error

	// GetByID retrieves a rule by its ID
	GetByID(ctx context.Context, id string) (*Rule, error)

	// GetActiveRules retrieves all active rules
	GetActiveRules(ctx context.Context) ([]*Rule, error)

	// GetByPlantID retrieves rules for a specific plant
	GetByPlantID(ctx context.Context, plantID string) ([]*Rule, error)

	// Update updates an existing rule
	Update(ctx context.Context, rule *Rule) error

	// Delete deletes a rule by ID
	Delete(ctx context.Context, id string) error
}

// AlertFilter defines filtering options for alerts
type AlertFilter struct {
	Status    *Status
	Severity  *Severity
	Type      *Type
	StartDate *time.Time
	EndDate   *time.Time
	Limit     int
	Offset    int
}

