package agent

import (
	"context"
)

// Orchestrator coordinates multiple AI agents and their interactions
// This is the main PORT for AI agent functionality
type Orchestrator interface {
	// ExecuteTask runs an agent task with the given context
	ExecuteTask(ctx context.Context, task *Task) (*TaskResult, error)

	// ScheduleTask schedules a task for later execution
	ScheduleTask(ctx context.Context, task *Task) error

	// GetTaskStatus retrieves the status of a scheduled task
	GetTaskStatus(ctx context.Context, taskID string) (*TaskStatus, error)

	// CancelTask cancels a running or scheduled task
	CancelTask(ctx context.Context, taskID string) error
}

// Task represents a unit of work for an agent
type Task struct {
	ID          string
	Type        TaskType
	PlantID     *string // Optional: specific plant context
	Input       map[string]interface{}
	Priority    Priority
	Constraints *Constraints
}

// TaskType defines the kind of agent task
type TaskType string

const (
	TaskTypeHealthAssessment    TaskType = "health_assessment"
	TaskTypeCareRecommendation  TaskType = "care_recommendation"
	TaskTypeDiagnosis           TaskType = "diagnosis"
	TaskTypeGrowthPrediction    TaskType = "growth_prediction"
	TaskTypeAnomalyDetection    TaskType = "anomaly_detection"
	TaskTypeCustom              TaskType = "custom"
)

// Priority defines task execution priority
type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityMedium   Priority = "medium"
	PriorityHigh     Priority = "high"
	PriorityUrgent   Priority = "urgent"
)

// Constraints define limits on task execution
type Constraints struct {
	MaxDuration  int64 // seconds
	MaxTokens    *int  // for LLM tasks
	MaxRetries   int
	RequiredTools []string
}

// TaskResult contains the output of an agent task
type TaskResult struct {
	TaskID    string
	Status    TaskResultStatus
	Output    map[string]interface{}
	Metadata  *TaskMetadata
	Error     *string
}

// TaskResultStatus indicates the outcome of a task
type TaskResultStatus string

const (
	TaskResultStatusSuccess TaskResultStatus = "success"
	TaskResultStatusFailed  TaskResultStatus = "failed"
	TaskResultStatusPartial TaskResultStatus = "partial"
)

// TaskMetadata contains execution information
type TaskMetadata struct {
	StartTime     int64
	EndTime       int64
	TokensUsed    int
	ToolsInvoked  []string
	ModelVersion  string
	Confidence    float64
}

// TaskStatus represents the current state of a task
type TaskStatus struct {
	TaskID     string
	Status     string // "pending", "running", "completed", "failed", "cancelled"
	Progress   float64 // 0.0 to 1.0
	Message    string
	UpdatedAt  int64
}

