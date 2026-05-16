package mqtt

import (
	"context"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"

	"github.com/lditzel94/plant-monitoring/internal/domain/sensor"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/config"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/observability"
)

// Client implements sensor.IngestionService for MQTT
type Client struct {
	client   mqtt.Client
	handler  sensor.MessageHandler
	logger   *observability.Logger
	metrics  *observability.Metrics
	cfg      config.MQTTConfig
	clientID string // Store the unique client ID for logging
}

// NewClient creates a new MQTT client
func NewClient(
	cfg config.MQTTConfig,
	handler sensor.MessageHandler,
	logger *observability.Logger,
	metrics *observability.Metrics,
) (*Client, error) {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(cfg.BrokerURL)

	// Generate unique client ID to prevent conflicts when multiple instances connect
	clientID := cfg.ClientID
	if clientID == "" {
		clientID = "plant-monitoring"
	}
	// Append UUID to ensure uniqueness
	uniqueClientID := fmt.Sprintf("%s-%s", clientID, uuid.New().String()[:8])
	opts.SetClientID(uniqueClientID)

	opts.SetKeepAlive(cfg.KeepAlive)
	opts.SetConnectTimeout(cfg.ConnectTimeout)

	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
		opts.SetPassword(cfg.Password)
	}

	// Enable automatic reconnection
	opts.SetAutoReconnect(true)
	opts.SetResumeSubs(true) // Resume subscriptions on reconnect

	c := &Client{
		handler:  handler,
		logger:   logger,
		metrics:  metrics,
		cfg:      cfg,
		clientID: uniqueClientID,
	}

	// Set connection handlers
	opts.SetOnConnectHandler(c.onConnect)
	opts.SetConnectionLostHandler(c.onConnectionLost)

	c.client = mqtt.NewClient(opts)

	return c, nil
}

// Start connects to the MQTT broker and subscribes to topics
func (c *Client) Start(ctx context.Context) error {
	token := c.client.Connect()
	if !token.WaitTimeout(c.cfg.ConnectTimeout) {
		return fmt.Errorf("connection timeout")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("connect to mqtt broker: %w", err)
	}

	c.logger.Info("connected to mqtt broker",
		observability.String("broker", c.cfg.BrokerURL),
		observability.String("client_id", c.clientID),
	)

	// Subscribe to configured topics
	for _, topic := range c.cfg.Topics {
		if err := c.Subscribe(ctx, topic); err != nil {
			return fmt.Errorf("subscribe to topic %s: %w", topic, err)
		}
	}

	return nil
}

// Stop disconnects from the MQTT broker
func (c *Client) Stop(ctx context.Context) error {
	c.client.Disconnect(250) // 250ms quiesce time
	c.logger.Info("disconnected from mqtt broker")
	return nil
}

// Subscribe subscribes to a topic
func (c *Client) Subscribe(ctx context.Context, topic string) error {
	c.logger.Info("subscribing to mqtt topic",
		observability.String("topic", topic),
		observability.Int("qos", int(c.cfg.QoS)),
	)

	token := c.client.Subscribe(topic, c.cfg.QoS, c.messageCallback)
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("subscribe timeout")
	}
	if err := token.Error(); err != nil {
		c.logger.Error("failed to subscribe to mqtt topic",
			observability.String("topic", topic),
			observability.Error(err),
		)
		return fmt.Errorf("subscribe: %w", err)
	}

	c.logger.Info("subscribed to mqtt topic",
		observability.String("topic", topic),
	)
	return nil
}

// Unsubscribe unsubscribes from a topic
func (c *Client) Unsubscribe(ctx context.Context, topic string) error {
	token := c.client.Unsubscribe(topic)
	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("unsubscribe timeout")
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("unsubscribe: %w", err)
	}

	c.logger.Info("unsubscribed from mqtt topic",
		observability.String("topic", topic),
	)
	return nil
}

// IsHealthy checks if the MQTT client is connected
func (c *Client) IsHealthy(ctx context.Context) bool {
	return c.client.IsConnected()
}

// messageCallback handles incoming MQTT messages
func (c *Client) messageCallback(client mqtt.Client, msg mqtt.Message) {
	topic := msg.Topic()
	payload := msg.Payload()

	// Log received message
	c.logger.Info("mqtt message received",
		observability.String("topic", topic),
		observability.String("payload", string(payload)),
		observability.Int("qos", int(msg.Qos())),
	)

	// Increment received counter
	if c.metrics != nil {
		c.metrics.MQTTMessagesReceived.WithLabelValues(topic).Inc()
	}

	// Convert to domain message
	message := &sensor.IncomingMessage{
		Topic:     topic,
		Payload:   payload,
		Timestamp: time.Now().Unix(),
		QoS:       msg.Qos(),
		Retained:  msg.Retained(),
	}

	// Handle message
	ctx := context.Background()
	if c.handler == nil {
		c.logger.Warn("mqtt handler is nil, skipping message processing",
			observability.String("topic", topic),
		)
		return
	}

	if err := c.handler.Handle(ctx, message); err != nil {
		c.logger.Error("failed to handle mqtt message",
			observability.String("topic", topic),
			observability.Error(err),
		)
		if c.metrics != nil {
			c.metrics.MQTTProcessingErrors.WithLabelValues(topic, "handler_error").Inc()
		}
		return
	}

	// Log successful processing
	c.logger.Info("mqtt message processed successfully",
		observability.String("topic", topic),
	)

	// Increment processed counter
	if c.metrics != nil {
		c.metrics.MQTTMessagesProcessed.WithLabelValues(topic).Inc()
	}
}

// onConnect is called when the client connects
func (c *Client) onConnect(client mqtt.Client) {
	c.logger.Info("mqtt client connected",
		observability.String("client_id", c.clientID),
	)
	// With SetResumeSubs(true), subscriptions are automatically resumed
	// No need to manually resubscribe here
}

// onConnectionLost is called when the connection is lost
func (c *Client) onConnectionLost(client mqtt.Client, err error) {
	c.logger.Error("mqtt connection lost",
		observability.Error(err),
	)
}
