package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all application configuration
type Config struct {
	App         AppConfig
	Database    DatabaseConfig
	MQTT        MQTTConfig
	HTTP        HTTPConfig
	Observability ObservabilityConfig
	LLM         LLMConfig
	Vision      VisionConfig
}

// AppConfig contains general application settings
type AppConfig struct {
	Name        string
	Environment string // development, staging, production
	Version     string
	Debug       bool
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	MigrationsPath  string
}

// MQTTConfig contains MQTT broker settings
type MQTTConfig struct {
	BrokerURL   string
	ClientID    string
	Username    string
	Password    string
	QoS         byte
	Topics      []string
	Retained    bool
	KeepAlive   time.Duration
	ConnectTimeout time.Duration
}

// HTTPConfig contains HTTP server settings
type HTTPConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	CORSEnabled     bool
	CORSOrigins     []string
}

// ObservabilityConfig contains logging, metrics, and tracing settings
type ObservabilityConfig struct {
	Logging LoggingConfig
	Metrics MetricsConfig
	Tracing TracingConfig
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level      string // debug, info, warn, error
	Format     string // json, console
	Output     string // stdout, stderr, file
	FilePath   string
}

// MetricsConfig contains metrics settings
type MetricsConfig struct {
	Enabled        bool
	Port           int
	Path           string
	Namespace      string
}

// TracingConfig contains tracing settings
type TracingConfig struct {
	Enabled      bool
	Provider     string // jaeger, zipkin, otlp
	Endpoint     string
	SampleRate   float64
	ServiceName  string
}

// LLMConfig contains LLM client settings
type LLMConfig struct {
	Provider    string // openai, anthropic, local
	APIKey      string
	ModelName   string
	MaxTokens   int
	Temperature float64
	Timeout     time.Duration
}

// VisionConfig contains vision service settings
type VisionConfig struct {
	Provider string // openai, local
	APIKey   string
	Endpoint string
	Timeout  time.Duration
}

// Load loads configuration from environment variables and config files
func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	setDefaults(v)

	// Read from config file
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./configs")
	v.AddConfigPath(".")

	// Read config file (optional)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config file: %w", err)
		}
		// Config file not found - use defaults and env vars
	}

	// Environment variables override config file
	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Unmarshal into config struct
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	// Validate configuration
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// App defaults
	v.SetDefault("app.name", "plant-monitoring")
	v.SetDefault("app.environment", "development")
	v.SetDefault("app.version", "0.1.0")
	v.SetDefault("app.debug", false)

	// Database defaults
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "postgres")
	v.SetDefault("database.password", "postgres")
	v.SetDefault("database.database", "plant_monitoring")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.maxopenconns", 25)
	v.SetDefault("database.maxidleconns", 5)
	v.SetDefault("database.connmaxlifetime", "15m")
	v.SetDefault("database.migrationspath", "./migrations")

	// MQTT defaults
	v.SetDefault("mqtt.brokerurl", "tcp://localhost:1883")
	v.SetDefault("mqtt.clientid", "plant-monitoring")
	v.SetDefault("mqtt.qos", 1)
	v.SetDefault("mqtt.topics", []string{"sensors/#"})
	v.SetDefault("mqtt.retained", false)
	v.SetDefault("mqtt.keepalive", "60s")
	v.SetDefault("mqtt.connecttimeout", "10s")

	// HTTP defaults
	v.SetDefault("http.host", "0.0.0.0")
	v.SetDefault("http.port", 8080)
	v.SetDefault("http.readtimeout", "10s")
	v.SetDefault("http.writetimeout", "10s")
	v.SetDefault("http.idletimeout", "60s")
	v.SetDefault("http.shutdowntimeout", "30s")
	v.SetDefault("http.corsenabled", true)
	v.SetDefault("http.corsorigins", []string{"*"})

	// Logging defaults
	v.SetDefault("observability.logging.level", "info")
	v.SetDefault("observability.logging.format", "json")
	v.SetDefault("observability.logging.output", "stdout")

	// Metrics defaults
	v.SetDefault("observability.metrics.enabled", true)
	v.SetDefault("observability.metrics.port", 9090)
	v.SetDefault("observability.metrics.path", "/metrics")
	v.SetDefault("observability.metrics.namespace", "plant_monitoring")

	// Tracing defaults
	v.SetDefault("observability.tracing.enabled", false)
	v.SetDefault("observability.tracing.provider", "jaeger")
	v.SetDefault("observability.tracing.samplerate", 0.1)
	v.SetDefault("observability.tracing.servicename", "plant-monitoring")

	// LLM defaults
	v.SetDefault("llm.provider", "openai")
	v.SetDefault("llm.modelname", "gpt-4")
	v.SetDefault("llm.maxtokens", 2000)
	v.SetDefault("llm.temperature", 0.7)
	v.SetDefault("llm.timeout", "60s")

	// Vision defaults
	v.SetDefault("vision.provider", "openai")
	v.SetDefault("vision.timeout", "60s")
}

// validate validates the configuration
func validate(cfg *Config) error {
	if cfg.App.Name == "" {
		return fmt.Errorf("app.name is required")
	}
	if cfg.Database.Host == "" {
		return fmt.Errorf("database.host is required")
	}
	if cfg.HTTP.Port <= 0 || cfg.HTTP.Port > 65535 {
		return fmt.Errorf("invalid http.port: %d", cfg.HTTP.Port)
	}
	return nil
}

// DSN returns the database connection string
func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, c.SSLMode,
	)
}

