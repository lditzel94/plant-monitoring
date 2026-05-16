package plant

import (
	"context"
	"fmt"
	"time"

	"github.com/lditzel94/plant-monitoring/internal/domain/plant"
	"github.com/lditzel94/plant-monitoring/pkg/clock"
	"github.com/lditzel94/plant-monitoring/pkg/uuid"
)

// Service provides business logic for plant management
type Service struct {
	plantRepo   plant.Repository
	speciesRepo plant.SpeciesRepository
	uuidGen     uuid.Generator
	clock       clock.Clock
}

// NewService creates a new plant service
func NewService(
	plantRepo plant.Repository,
	speciesRepo plant.SpeciesRepository,
	uuidGen uuid.Generator,
	clk clock.Clock,
) *Service {
	return &Service{
		plantRepo:   plantRepo,
		speciesRepo: speciesRepo,
		uuidGen:     uuidGen,
		clock:       clk,
	}
}

// CreatePlantRequest represents a request to create a new plant
type CreatePlantRequest struct {
	SpeciesID  string
	Name       string
	Location   string
	AcquiredAt time.Time
	Metadata   map[string]string
}

// CreatePlant creates a new plant
func (s *Service) CreatePlant(ctx context.Context, req *CreatePlantRequest) (*plant.Plant, error) {
	// Validate species exists
	species, err := s.speciesRepo.GetByID(ctx, req.SpeciesID)
	if err != nil {
		return nil, fmt.Errorf("get species: %w", err)
	}
	if species == nil {
		return nil, fmt.Errorf("species not found: %s", req.SpeciesID)
	}

	now := s.clock.Now()
	p := &plant.Plant{
		ID:         s.uuidGen.Generate(),
		SpeciesID:  req.SpeciesID,
		Name:       req.Name,
		Location:   req.Location,
		AcquiredAt: req.AcquiredAt,
		Status:     plant.StatusHealthy,
		Metadata:   req.Metadata,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.plantRepo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("create plant: %w", err)
	}

	return p, nil
}

// GetPlant retrieves a plant by ID
func (s *Service) GetPlant(ctx context.Context, id string) (*plant.Plant, error) {
	p, err := s.plantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get plant: %w", err)
	}
	return p, nil
}

// UpdatePlantStatusRequest represents a request to update plant status
type UpdatePlantStatusRequest struct {
	PlantID string
	Status  plant.Status
}

// UpdatePlantStatus updates the status of a plant
func (s *Service) UpdatePlantStatus(ctx context.Context, req *UpdatePlantStatusRequest) error {
	p, err := s.plantRepo.GetByID(ctx, req.PlantID)
	if err != nil {
		return fmt.Errorf("get plant: %w", err)
	}
	if p == nil {
		return fmt.Errorf("plant not found: %s", req.PlantID)
	}

	if !req.Status.IsValid() {
		return fmt.Errorf("invalid status: %s", req.Status)
	}

	p.Status = req.Status
	p.UpdatedAt = s.clock.Now()

	if err := s.plantRepo.Update(ctx, p); err != nil {
		return fmt.Errorf("update plant: %w", err)
	}

	return nil
}

// ListPlants retrieves plants with optional filters
func (s *Service) ListPlants(ctx context.Context, filter plant.ListFilter) ([]*plant.Plant, error) {
	plants, err := s.plantRepo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list plants: %w", err)
	}
	return plants, nil
}

// DeletePlant deletes a plant by ID
func (s *Service) DeletePlant(ctx context.Context, id string) error {
	if err := s.plantRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete plant: %w", err)
	}
	return nil
}

