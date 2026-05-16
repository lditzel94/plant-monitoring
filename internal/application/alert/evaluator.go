package alert

import (
	"context"
	"fmt"

	"github.com/lditzel94/plant-monitoring/internal/domain/alert"
	"github.com/lditzel94/plant-monitoring/internal/domain/sensor"
)

// Evaluator evaluates sensor readings against alert rules
type Evaluator struct {
	alertService *Service
	ruleRepo     alert.RuleRepository
}

// NewEvaluator creates a new alert evaluator
func NewEvaluator(alertService *Service, ruleRepo alert.RuleRepository) *Evaluator {
	return &Evaluator{
		alertService: alertService,
		ruleRepo:     ruleRepo,
	}
}

// EvaluateReading checks a sensor reading against all active rules
func (e *Evaluator) EvaluateReading(ctx context.Context, reading *sensor.Reading) error {
	// Get all active rules
	rules, err := e.ruleRepo.GetActiveRules(ctx)
	if err != nil {
		return fmt.Errorf("get active rules: %w", err)
	}

	// Filter rules applicable to this plant
	for _, rule := range rules {
		if rule.PlantID != nil && *rule.PlantID != reading.PlantID {
			continue
		}

		// Evaluate the rule condition
		if e.evaluateCondition(rule.Condition, reading) {
			// Condition met - create an alert
			req := &CreateAlertRequest{
				PlantID:     reading.PlantID,
				Type:        rule.Type,
				Severity:    rule.Severity,
				Title:       fmt.Sprintf("Alert: %s", rule.Type),
				Description: e.buildDescription(rule, reading),
				Metadata: map[string]interface{}{
					"rule_id":   rule.ID,
					"sensor_id": reading.SensorID,
					"reading_id": reading.ID,
				},
			}

			if _, err := e.alertService.CreateAlert(ctx, req); err != nil {
				return fmt.Errorf("create alert: %w", err)
			}
		}
	}

	return nil
}

// evaluateCondition checks if a condition is met by a reading
func (e *Evaluator) evaluateCondition(condition alert.Condition, reading *sensor.Reading) bool {
	var value *float64

	// Extract the relevant field from the reading
	switch condition.Field {
	case "temperature":
		value = reading.Temperature
	case "humidity":
		value = reading.Humidity
	case "light_level":
		value = reading.LightLevel
	case "soil_moisture":
		value = reading.SoilMoisture
	case "soil_ph":
		value = reading.SoilPH
	default:
		return false
	}

	if value == nil {
		return false
	}

	// Evaluate based on operator
	threshold, ok := condition.Value.(float64)
	if !ok {
		return false
	}

	switch condition.Operator {
	case "gt":
		return *value > threshold
	case "lt":
		return *value < threshold
	case "eq":
		return *value == threshold
	case "gte":
		return *value >= threshold
	case "lte":
		return *value <= threshold
	default:
		return false
	}
}

// buildDescription creates a human-readable description for an alert
func (e *Evaluator) buildDescription(rule *alert.Rule, reading *sensor.Reading) string {
	return fmt.Sprintf("Condition triggered: %s %s %v at sensor %s",
		rule.Condition.Field,
		rule.Condition.Operator,
		rule.Condition.Value,
		reading.SensorID,
	)
}

