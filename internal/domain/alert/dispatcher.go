package alert

import (
	"context"
)

// Dispatcher defines the PORT for sending alerts to external systems
// Implementations might include: email, SMS, push notifications, webhooks
type Dispatcher interface {
	// Dispatch sends an alert through configured channels
	Dispatch(ctx context.Context, alert *Alert) error

	// DispatchBatch sends multiple alerts efficiently
	DispatchBatch(ctx context.Context, alerts []*Alert) error

	// IsHealthy checks if the dispatcher is operational
	IsHealthy(ctx context.Context) bool
}

// Channel represents a notification channel
type Channel interface {
	// Send sends an alert through this specific channel
	Send(ctx context.Context, alert *Alert) error

	// Name returns the channel identifier
	Name() string

	// IsEnabled checks if this channel is currently enabled
	IsEnabled() bool
}

