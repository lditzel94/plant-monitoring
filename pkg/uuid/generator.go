package uuid

import (
	"github.com/google/uuid"
)

// Generator defines the interface for generating UUIDs
type Generator interface {
	Generate() string
}

// DefaultGenerator uses Google's UUID library
type DefaultGenerator struct{}

// NewGenerator creates a new UUID generator
func NewGenerator() Generator {
	return &DefaultGenerator{}
}

// Generate generates a new UUID v4
func (g *DefaultGenerator) Generate() string {
	return uuid.New().String()
}

