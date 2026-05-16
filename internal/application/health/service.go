package health

import (
	"context"
	"fmt"
	"time"

	"github.com/lditzel94/plant-monitoring/internal/domain/agent"
	"github.com/lditzel94/plant-monitoring/internal/domain/health"
	"github.com/lditzel94/plant-monitoring/internal/domain/sensor"
	"github.com/lditzel94/plant-monitoring/pkg/clock"
	"github.com/lditzel94/plant-monitoring/pkg/uuid"
)

// Service provides business logic for health assessments
type Service struct {
	assessmentRepo health.Repository
	sensorRepo     sensor.Repository
	orchestrator   agent.Orchestrator
	visionAnalyzer agent.VisionAnalyzer
	uuidGen        uuid.Generator
	clock          clock.Clock
}

// NewService creates a new health assessment service
func NewService(
	assessmentRepo health.Repository,
	sensorRepo sensor.Repository,
	orchestrator agent.Orchestrator,
	visionAnalyzer agent.VisionAnalyzer,
	uuidGen uuid.Generator,
	clk clock.Clock,
) *Service {
	return &Service{
		assessmentRepo: assessmentRepo,
		sensorRepo:     sensorRepo,
		orchestrator:   orchestrator,
		visionAnalyzer: visionAnalyzer,
		uuidGen:        uuidGen,
		clock:          clk,
	}
}

// GenerateAssessmentRequest represents a request to generate a health assessment
type GenerateAssessmentRequest struct {
	PlantID  string
	ImageID  *string // Optional: include vision analysis
	Priority agent.Priority
}

// GenerateAssessment creates a comprehensive health assessment for a plant
func (s *Service) GenerateAssessment(ctx context.Context, req *GenerateAssessmentRequest) (*health.Assessment, error) {
	// Create an agent task for health assessment
	task := &agent.Task{
		ID:       s.uuidGen.Generate(),
		Type:     agent.TaskTypeHealthAssessment,
		PlantID:  &req.PlantID,
		Priority: req.Priority,
		Input: map[string]interface{}{
			"plant_id": req.PlantID,
			"image_id": req.ImageID,
		},
	}

	// Execute the task via orchestrator
	result, err := s.orchestrator.ExecuteTask(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("execute assessment task: %w", err)
	}

	if result.Status != agent.TaskResultStatusSuccess {
		errMsg := "unknown error"
		if result.Error != nil {
			errMsg = *result.Error
		}
		return nil, fmt.Errorf("assessment task failed: %s", errMsg)
	}

	// Build assessment from task result
	assessment := s.buildAssessmentFromResult(req.PlantID, result)

	// Store the assessment
	if err := s.assessmentRepo.Create(ctx, assessment); err != nil {
		return nil, fmt.Errorf("store assessment: %w", err)
	}

	return assessment, nil
}

// GetLatestAssessment retrieves the most recent assessment for a plant
func (s *Service) GetLatestAssessment(ctx context.Context, plantID string) (*health.Assessment, error) {
	assessment, err := s.assessmentRepo.GetLatest(ctx, plantID)
	if err != nil {
		return nil, fmt.Errorf("get latest assessment: %w", err)
	}
	return assessment, nil
}

// GetAssessmentsByPlant retrieves all assessments for a plant
func (s *Service) GetAssessmentsByPlant(ctx context.Context, plantID string, filter health.AssessmentFilter) ([]*health.Assessment, error) {
	assessments, err := s.assessmentRepo.GetByPlantID(ctx, plantID, filter)
	if err != nil {
		return nil, fmt.Errorf("get assessments: %w", err)
	}
	return assessments, nil
}

// GetAssessmentTrend retrieves assessment trend over time
func (s *Service) GetAssessmentTrend(ctx context.Context, plantID string, startTime, endTime time.Time) ([]*health.AssessmentSummary, error) {
	trend, err := s.assessmentRepo.GetTrend(ctx, plantID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("get assessment trend: %w", err)
	}
	return trend, nil
}

// buildAssessmentFromResult converts agent task result to health assessment
func (s *Service) buildAssessmentFromResult(plantID string, result *agent.TaskResult) *health.Assessment {
	now := s.clock.Now()

	overallScore := s.extractFloat(result.Output, "overall_score", 0.5)
	status := s.extractStatus(result.Output, "status")

	var confidence float64
	var modelVersion string
	if result.Metadata != nil {
		confidence = result.Metadata.Confidence
		modelVersion = result.Metadata.ModelVersion
	}

	return &health.Assessment{
		ID:           s.uuidGen.Generate(),
		PlantID:      plantID,
		Timestamp:    now,
		OverallScore: overallScore,
		Status:       status,
		Confidence:   confidence,
		ModelVersion: modelVersion,
		CreatedAt:    now,
	}
}

func (s *Service) extractFloat(output map[string]interface{}, key string, defaultVal float64) float64 {
	if val, ok := output[key].(float64); ok {
		return val
	}
	return defaultVal
}

func (s *Service) extractStatus(output map[string]interface{}, key string) health.Status {
	if val, ok := output[key].(string); ok {
		return health.Status(val)
	}
	return health.StatusFair
}

