package agent

import (
	"context"
	"fmt"

	"github.com/lditzel94/plant-monitoring/internal/domain/agent"
)

// NoopLLMClient satisfies agent.LLMClient with no-op implementations.
type NoopLLMClient struct{}

func (n *NoopLLMClient) Complete(ctx context.Context, req *agent.CompletionRequest) (*agent.CompletionResponse, error) {
	return nil, fmt.Errorf("LLM not configured")
}
func (n *NoopLLMClient) Chat(ctx context.Context, messages []*agent.ChatMessage) (*agent.ChatResponse, error) {
	return nil, fmt.Errorf("LLM not configured")
}
func (n *NoopLLMClient) Stream(ctx context.Context, req *agent.CompletionRequest) (<-chan *agent.CompletionChunk, error) {
	return nil, fmt.Errorf("LLM not configured")
}
func (n *NoopLLMClient) IsHealthy(ctx context.Context) bool { return false }
func (n *NoopLLMClient) ModelInfo() agent.ModelInfo          { return agent.ModelInfo{} }

// NoopVisionAnalyzer satisfies agent.VisionAnalyzer with no-op implementations.
type NoopVisionAnalyzer struct{}

func (n *NoopVisionAnalyzer) AnalyzeImage(ctx context.Context, req *agent.VisionRequest) (*agent.VisionResponse, error) {
	return nil, fmt.Errorf("vision not configured")
}
func (n *NoopVisionAnalyzer) DetectIssues(ctx context.Context, imageID string) ([]*agent.DetectedIssue, error) {
	return nil, fmt.Errorf("vision not configured")
}
func (n *NoopVisionAnalyzer) ClassifySpecies(ctx context.Context, imageID string) (*agent.SpeciesClassification, error) {
	return nil, fmt.Errorf("vision not configured")
}
func (n *NoopVisionAnalyzer) CompareImages(ctx context.Context, id1, id2 string) (*agent.ComparisonResult, error) {
	return nil, fmt.Errorf("vision not configured")
}
func (n *NoopVisionAnalyzer) IsHealthy(ctx context.Context) bool { return false }

// NoopToolRegistry satisfies agent.ToolRegistry with no-op implementations.
type NoopToolRegistry struct{}

func (n *NoopToolRegistry) RegisterTool(tool agent.Tool) error { return nil }
func (n *NoopToolRegistry) GetTool(name string) (agent.Tool, error) {
	return nil, fmt.Errorf("no tools registered")
}
func (n *NoopToolRegistry) ListTools() []agent.ToolInfo { return nil }
func (n *NoopToolRegistry) ExecuteTool(ctx context.Context, name string, params map[string]interface{}) (*agent.ToolResult, error) {
	return nil, fmt.Errorf("no tools registered")
}
