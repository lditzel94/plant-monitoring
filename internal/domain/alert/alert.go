package alert

import (
	"time"
)

// Alert represents a notification about plant conditions or required actions
type Alert struct {
	ID          string
	PlantID     string
	Type        Type
	Severity    Severity
	Title       string
	Description string
	TriggeredAt time.Time
	ResolvedAt  *time.Time
	Status      Status
	Metadata    map[string]interface{}
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Type represents the category of alert
type Type string

const (
	TypeSensorAnomaly     Type = "sensor_anomaly"
	TypeCareOverdue       Type = "care_overdue"
	TypeHealthDegradation Type = "health_degradation"
	TypeDeviceOffline     Type = "device_offline"
	TypeEnvironmentIssue  Type = "environment_issue"
	TypeCustom            Type = "custom"
)

// Severity represents how critical an alert is
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// Status represents the current state of an alert
type Status string

const (
	StatusActive      Status = "active"
	StatusAcknowledged Status = "acknowledged"
	StatusResolved    Status = "resolved"
	StatusDismissed   Status = "dismissed"
)

// Rule defines conditions that trigger alerts
type Rule struct {
	ID          string
	PlantID     *string // Nil means applies to all plants
	SpeciesID   *string // Nil means applies to all species
	Type        Type
	Severity    Severity
	Condition   Condition
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Condition defines the trigger logic for a rule
type Condition struct {
	Field    string      // e.g., "temperature", "humidity", "soil_moisture"
	Operator string      // e.g., "gt", "lt", "eq", "between"
	Value    interface{} // Threshold value(s)
	Duration *time.Duration // Optional: condition must persist for this duration
}

