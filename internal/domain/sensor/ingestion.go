package sensor

import (
	"context"
)

// IngestionService defines the PORT for ingesting sensor data
// Implemented by infrastructure layer (e.g., MQTT adapter)
type IngestionService interface {
	// Start begins listening for sensor data
	Start(ctx context.Context) error

	// Stop gracefully stops the ingestion service
	Stop(ctx context.Context) error

	// Subscribe subscribes to sensor data for a specific topic/device
	Subscribe(ctx context.Context, topic string) error

	// Unsubscribe unsubscribes from a topic
	Unsubscribe(ctx context.Context, topic string) error

	// IsHealthy checks if the ingestion service is operational
	IsHealthy(ctx context.Context) bool
}

// MessageHandler processes incoming sensor messages
type MessageHandler interface {
	// Handle processes a raw sensor message
	Handle(ctx context.Context, message *IncomingMessage) error
}

// IncomingMessage represents a raw message from an IoT device
type IncomingMessage struct {
	Topic     string
	Payload   []byte
	Timestamp int64
	QoS       byte
	Retained  bool
}

