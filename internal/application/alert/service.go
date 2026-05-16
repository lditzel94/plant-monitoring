package alert

import (
	"context"
	"fmt"

	"github.com/lditzel94/plant-monitoring/internal/domain/alert"
	"github.com/lditzel94/plant-monitoring/pkg/clock"
	"github.com/lditzel94/plant-monitoring/pkg/uuid"
)

// Service provides business logic for alert management
type Service struct {
	alertRepo  alert.Repository
	ruleRepo   alert.RuleRepository
	dispatcher alert.Dispatcher
	uuidGen    uuid.Generator
	clock      clock.Clock
}

// NewService creates a new alert service
func NewService(
	alertRepo alert.Repository,
	ruleRepo alert.RuleRepository,
	dispatcher alert.Dispatcher,
	uuidGen uuid.Generator,
	clk clock.Clock,
) *Service {
	return &Service{
		alertRepo:  alertRepo,
		ruleRepo:   ruleRepo,
		dispatcher: dispatcher,
		uuidGen:    uuidGen,
		clock:      clk,
	}
}

// CreateAlertRequest represents a request to create an alert
type CreateAlertRequest struct {
	PlantID     string
	Type        alert.Type
	Severity    alert.Severity
	Title       string
	Description string
	Metadata    map[string]interface{}
}

// CreateAlert creates and dispatches a new alert.
// If the alert is persisted but dispatch fails, the alert is returned alongside the error
// so callers can reference it (it exists in the DB). Callers must check both return values.
func (s *Service) CreateAlert(ctx context.Context, req *CreateAlertRequest) (*alert.Alert, error) {
	now := s.clock.Now()
	a := &alert.Alert{
		ID:          s.uuidGen.Generate(),
		PlantID:     req.PlantID,
		Type:        req.Type,
		Severity:    req.Severity,
		Title:       req.Title,
		Description: req.Description,
		TriggeredAt: now,
		Status:      alert.StatusActive,
		Metadata:    req.Metadata,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.alertRepo.Create(ctx, a); err != nil {
		return nil, fmt.Errorf("create alert: %w", err)
	}

	if err := s.dispatcher.Dispatch(ctx, a); err != nil {
		return a, fmt.Errorf("dispatch alert: %w", err)
	}

	return a, nil
}

// ResolveAlert marks an alert as resolved
func (s *Service) ResolveAlert(ctx context.Context, alertID string) error {
	if err := s.alertRepo.Resolve(ctx, alertID); err != nil {
		return fmt.Errorf("resolve alert: %w", err)
	}
	return nil
}

// DismissAlert marks an alert as dismissed
func (s *Service) DismissAlert(ctx context.Context, alertID string) error {
	if err := s.alertRepo.Dismiss(ctx, alertID); err != nil {
		return fmt.Errorf("dismiss alert: %w", err)
	}
	return nil
}

// GetActiveAlerts retrieves all active alerts
func (s *Service) GetActiveAlerts(ctx context.Context) ([]*alert.Alert, error) {
	alerts, err := s.alertRepo.GetActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("get active alerts: %w", err)
	}
	return alerts, nil
}

// GetAlertsByPlant retrieves alerts for a specific plant
func (s *Service) GetAlertsByPlant(ctx context.Context, plantID string, filter alert.AlertFilter) ([]*alert.Alert, error) {
	alerts, err := s.alertRepo.GetByPlantID(ctx, plantID, filter)
	if err != nil {
		return nil, fmt.Errorf("get alerts by plant: %w", err)
	}
	return alerts, nil
}

// CreateRuleRequest represents a request to create an alert rule
type CreateRuleRequest struct {
	PlantID   *string
	SpeciesID *string
	Type      alert.Type
	Severity  alert.Severity
	Condition alert.Condition
}

// CreateRule creates a new alert rule
func (s *Service) CreateRule(ctx context.Context, req *CreateRuleRequest) (*alert.Rule, error) {
	now := s.clock.Now()
	rule := &alert.Rule{
		ID:        s.uuidGen.Generate(),
		PlantID:   req.PlantID,
		SpeciesID: req.SpeciesID,
		Type:      req.Type,
		Severity:  req.Severity,
		Condition: req.Condition,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.ruleRepo.Create(ctx, rule); err != nil {
		return nil, fmt.Errorf("create rule: %w", err)
	}

	return rule, nil
}

// GetActiveRules retrieves all active alert rules
func (s *Service) GetActiveRules(ctx context.Context) ([]*alert.Rule, error) {
	rules, err := s.ruleRepo.GetActiveRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("get active rules: %w", err)
	}
	return rules, nil
}

