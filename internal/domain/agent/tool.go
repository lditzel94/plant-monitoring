package agent

import (
	"context"
)

// ToolRegistry manages tools that agents can use
// MCP-style tool registration and execution
type ToolRegistry interface {
	// RegisterTool adds a new tool to the registry
	RegisterTool(tool Tool) error

	// GetTool retrieves a tool by name
	GetTool(name string) (Tool, error)

	// ListTools returns all available tools
	ListTools() []ToolInfo

	// ExecuteTool executes a tool with the given parameters
	ExecuteTool(ctx context.Context, name string, params map[string]interface{}) (*ToolResult, error)
}

// Tool represents an executable function that agents can invoke
type Tool interface {
	// Name returns the unique identifier for this tool
	Name() string

	// Description returns a human-readable description
	Description() string

	// Parameters returns the schema for tool parameters
	Parameters() ParameterSchema

	// Execute runs the tool with the given parameters
	Execute(ctx context.Context, params map[string]interface{}) (*ToolResult, error)
}

// ToolInfo provides metadata about a tool
type ToolInfo struct {
	Name        string
	Description string
	Category    string // e.g., "sensor", "care", "analysis"
	Parameters  ParameterSchema
}

// ParameterSchema defines expected parameters for a tool
type ParameterSchema struct {
	Required []string
	Properties map[string]ParameterProperty
}

// ParameterProperty describes a single parameter
type ParameterProperty struct {
	Type        string // "string", "number", "boolean", "object", "array"
	Description string
	Default     interface{}
	Enum        []interface{} // Optional: allowed values
}

// ToolResult contains the output of tool execution
type ToolResult struct {
	Success bool
	Output  map[string]interface{}
	Error   *string
	Metadata map[string]interface{}
}

// ResourceProvider exposes system resources to agents (MCP-style)
type ResourceProvider interface {
	// GetResource retrieves a resource by URI
	GetResource(ctx context.Context, uri string) (interface{}, error)

	// ListResources returns available resources
	ListResources(ctx context.Context) ([]ResourceInfo, error)

	// SubscribeToResource sets up a subscription for resource updates
	SubscribeToResource(ctx context.Context, uri string, callback ResourceCallback) error
}

// ResourceInfo describes an available resource
type ResourceInfo struct {
	URI         string
	Type        string // "plant", "sensor_data", "image", etc.
	Description string
	Metadata    map[string]interface{}
}

// ResourceCallback is called when a subscribed resource changes
type ResourceCallback func(ctx context.Context, resource interface{}) error

