package plant

import (
	"context"
)

// Repository defines the interface for plant persistence
// This is a PORT in hexagonal architecture - implemented by infrastructure layer
type Repository interface {
	// Create creates a new plant
	Create(ctx context.Context, plant *Plant) error

	// GetByID retrieves a plant by its ID
	GetByID(ctx context.Context, id string) (*Plant, error)

	// Update updates an existing plant
	Update(ctx context.Context, plant *Plant) error

	// Delete deletes a plant by ID
	Delete(ctx context.Context, id string) error

	// List retrieves plants with optional filters
	List(ctx context.Context, filter ListFilter) ([]*Plant, error)

	// GetByLocation retrieves all plants in a location
	GetByLocation(ctx context.Context, location string) ([]*Plant, error)
}

// SpeciesRepository defines the interface for plant species persistence
type SpeciesRepository interface {
	// Create creates a new species
	Create(ctx context.Context, species *PlantSpecies) error

	// GetByID retrieves a species by its ID
	GetByID(ctx context.Context, id string) (*PlantSpecies, error)

	// GetByScientificName retrieves a species by scientific name
	GetByScientificName(ctx context.Context, name string) (*PlantSpecies, error)

	// List retrieves all species
	List(ctx context.Context) ([]*PlantSpecies, error)

	// Update updates an existing species
	Update(ctx context.Context, species *PlantSpecies) error
}

// ListFilter defines filtering options for listing plants
type ListFilter struct {
	Status   *Status
	Location *string
	Limit    int
	Offset   int
}

