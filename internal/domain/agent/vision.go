package agent

import (
	"context"
)

// VisionAnalyzer defines the PORT for image analysis and computer vision
// Can be implemented using various services (OpenAI Vision, local models, etc.)
type VisionAnalyzer interface {
	// AnalyzeImage analyzes a plant image for health indicators
	AnalyzeImage(ctx context.Context, request *VisionRequest) (*VisionResponse, error)

	// DetectIssues identifies specific problems in an image
	DetectIssues(ctx context.Context, imageID string) ([]*DetectedIssue, error)

	// ClassifySpecies attempts to identify plant species from an image
	ClassifySpecies(ctx context.Context, imageID string) (*SpeciesClassification, error)

	// CompareImages compares two images to detect changes (growth, health)
	CompareImages(ctx context.Context, imageID1, imageID2 string) (*ComparisonResult, error)

	// IsHealthy checks if the vision service is available
	IsHealthy(ctx context.Context) bool
}

// VisionRequest represents a request for image analysis
type VisionRequest struct {
	ImageID     string
	ImageURL    *string // Optional: direct URL
	ImageData   []byte  // Optional: raw image data
	AnalysisType VisionAnalysisType
	PlantID     *string // Optional: context for analysis
	Prompt      *string // Optional: custom analysis prompt
}

// VisionAnalysisType defines the type of vision analysis
type VisionAnalysisType string

const (
	AnalysisTypeHealth        VisionAnalysisType = "health"
	AnalysisTypeDisease       VisionAnalysisType = "disease"
	AnalysisTypeGrowth        VisionAnalysisType = "growth"
	AnalysisTypePest          VisionAnalysisType = "pest"
	AnalysisTypeSpecies       VisionAnalysisType = "species"
	AnalysisTypeComprehensive VisionAnalysisType = "comprehensive"
)

// VisionResponse contains the results of image analysis
type VisionResponse struct {
	ImageID     string
	AnalysisType VisionAnalysisType
	Summary     string
	Details     map[string]interface{}
	Issues      []*DetectedIssue
	Confidence  float64
	ModelVersion string
}

// DetectedIssue represents a problem identified in an image
type DetectedIssue struct {
	Type        string
	Severity    string
	Confidence  float64
	Description string
	Location    *BoundingBox
	Recommendation string
}

// BoundingBox defines a rectangular region in an image
type BoundingBox struct {
	X      int
	Y      int
	Width  int
	Height int
}

// SpeciesClassification represents a species identification result
type SpeciesClassification struct {
	ScientificName string
	CommonName     string
	Confidence     float64
	Alternatives   []*AlternativeSpecies
}

// AlternativeSpecies represents an alternative species match
type AlternativeSpecies struct {
	ScientificName string
	CommonName     string
	Confidence     float64
}

// ComparisonResult represents the result of comparing two images
type ComparisonResult struct {
	GrowthDetected bool
	HealthChange   string // "improved", "declined", "stable"
	Differences    []string
	Measurements   *MeasurementComparison
}

// MeasurementComparison compares measurements between two images
type MeasurementComparison struct {
	HeightChange   *float64 // cm
	LeafCountChange *int
	AreaChange     *float64 // cm²
}

