package agent

import (
	"context"
)

// LLMClient defines the PORT for interacting with Large Language Models
// Abstracts different LLM providers (OpenAI, Anthropic, local models)
type LLMClient interface {
	// Complete generates a text completion
	Complete(ctx context.Context, request *CompletionRequest) (*CompletionResponse, error)

	// Chat generates a chat-based completion
	Chat(ctx context.Context, messages []*ChatMessage) (*ChatResponse, error)

	// Stream generates a streaming completion
	Stream(ctx context.Context, request *CompletionRequest) (<-chan *CompletionChunk, error)

	// IsHealthy checks if the LLM service is available
	IsHealthy(ctx context.Context) bool

	// ModelInfo returns information about the model being used
	ModelInfo() ModelInfo
}

// CompletionRequest represents a request for text completion
type CompletionRequest struct {
	Prompt      string
	MaxTokens   int
	Temperature float64
	StopSequences []string
	Metadata    map[string]string
}

// CompletionResponse contains the LLM's response
type CompletionResponse struct {
	Text         string
	TokensUsed   int
	FinishReason string
	ModelVersion string
}

// ChatMessage represents a message in a conversation
type ChatMessage struct {
	Role    MessageRole
	Content string
	Name    *string // Optional: function/tool name
}

// MessageRole defines the role of a message sender
type MessageRole string

const (
	RoleSystem    MessageRole = "system"
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleFunction  MessageRole = "function"
)

// ChatResponse contains the chat completion response
type ChatResponse struct {
	Message      *ChatMessage
	TokensUsed   int
	FinishReason string
	ModelVersion string
}

// CompletionChunk represents a chunk in a streaming response
type CompletionChunk struct {
	Text  string
	Done  bool
	Error error
}

// ModelInfo provides information about an LLM
type ModelInfo struct {
	Provider    string
	ModelName   string
	Version     string
	MaxTokens   int
	Capabilities []string
}

