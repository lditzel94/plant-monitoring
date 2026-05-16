package health

import (
	"time"
)

// Assessment represents an AI-generated health evaluation of a plant
type Assessment struct {
	ID          string
	PlantID     string
	Timestamp   time.Time
	OverallScore float64 // 0.0 to 1.0
	Status      Status
	Insights    []Insight
	Recommendations []Recommendation
	ImageAnalysis *ImageAnalysis
	SensorAnalysis *SensorAnalysis
	Confidence  float64 // 0.0 to 1.0 - AI model confidence
	ModelVersion string
	CreatedAt   time.Time
}

// Status represents the overall health status
type Status string

const (
	StatusExcellent Status = "excellent"
	StatusGood      Status = "good"
	StatusFair      Status = "fair"
	StatusPoor      Status = "poor"
	StatusCritical  Status = "critical"
)

// Insight represents an observation about plant health
type Insight struct {
	Category    string // e.g., "growth", "disease", "stress"
	Description string
	Severity    string // "info", "warning", "critical"
	Source      string // "vision", "sensor", "pattern"
}

// Recommendation represents an actionable suggestion
type Recommendation struct {
	Action      string // e.g., "increase_watering", "reduce_light"
	Priority    string // "low", "medium", "high", "urgent"
	Description string
	Reasoning   string
}

// ImageAnalysis contains results from vision AI analysis
type ImageAnalysis struct {
	ImageID     string
	DetectedIssues []DetectedIssue
	GrowthMetrics *GrowthMetrics
	ColorAnalysis *ColorAnalysis
}

// DetectedIssue represents a visual problem identified by AI
type DetectedIssue struct {
	Type        string // e.g., "leaf_yellowing", "pest", "disease"
	Confidence  float64
	Location    *BoundingBox // Optional: where in the image
	Description string
}

// BoundingBox represents a region in an image
type BoundingBox struct {
	X      int
	Y      int
	Width  int
	Height int
}

// GrowthMetrics represents growth measurements
type GrowthMetrics struct {
	LeafCount    *int
	Height       *float64 // cm
	Width        *float64 // cm
	LeafArea     *float64 // cm²
	GrowthRate   *float64 // change since last assessment
}

// ColorAnalysis represents color-based health indicators
type ColorAnalysis struct {
	AverageGreenness float64 // 0.0 to 1.0
	Vibrancy         float64
	Uniformity       float64
}

// SensorAnalysis contains insights from sensor data
type SensorAnalysis struct {
	EnvironmentScore float64 // 0.0 to 1.0
	Trends           []Trend
	Anomalies        []Anomaly
}

// Trend represents a pattern in sensor data
type Trend struct {
	Metric    string // e.g., "temperature", "humidity"
	Direction string // "increasing", "decreasing", "stable"
	Rate      float64
	IsHealthy bool
}

// Anomaly represents unusual sensor readings
type Anomaly struct {
	Metric      string
	Timestamp   time.Time
	Value       float64
	ExpectedMin float64
	ExpectedMax float64
	Severity    string
}

