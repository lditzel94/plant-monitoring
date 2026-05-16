package health

import (
	"context"
	"time"
)

// Repository defines the interface for health assessment persistence
type Repository interface {
	// Create stores a new health assessment
	Create(ctx context.Context, assessment *Assessment) error

	// GetByID retrieves an assessment by its ID
	GetByID(ctx context.Context, id string) (*Assessment, error)

	// GetLatest retrieves the most recent assessment for a plant
	GetLatest(ctx context.Context, plantID string) (*Assessment, error)

	// GetByPlantID retrieves all assessments for a plant
	GetByPlantID(ctx context.Context, plantID string, filter AssessmentFilter) ([]*Assessment, error)

	// GetTrend retrieves assessment scores over time for trend analysis
	GetTrend(ctx context.Context, plantID string, startTime, endTime time.Time) ([]*AssessmentSummary, error)
}

// AssessmentFilter defines filtering options
type AssessmentFilter struct {
	MinScore  *float64
	MaxScore  *float64
	Status    *Status
	StartDate *time.Time
	EndDate   *time.Time
	Limit     int
	Offset    int
}

// AssessmentSummary is a lightweight version for trend analysis
type AssessmentSummary struct {
	ID           string
	PlantID      string
	Timestamp    time.Time
	OverallScore float64
	Status       Status
}

