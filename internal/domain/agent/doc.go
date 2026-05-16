// Package agent defines ports (interfaces) for AI agent functionality.
//
// This package provides extension points for:
//   - Agent orchestration (multi-agent workflows)
//   - LLM interactions (OpenAI, Anthropic, local models)
//   - Vision analysis (image-based health assessment)
//   - Tool registry (MCP-style agent tools)
//   - Resource providers (system data exposed to agents)
//
// All interfaces are implemented in the infrastructure layer.
// This package contains NO implementations - only contracts.
package agent

