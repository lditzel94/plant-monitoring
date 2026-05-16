package observability

import (
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/lditzel94/plant-monitoring/internal/infrastructure/config"
)

// Metrics contains Prometheus metrics collectors
type Metrics struct {
	// HTTP metrics
	HTTPRequestsTotal   *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec

	// MQTT metrics
	MQTTMessagesReceived *prometheus.CounterVec
	MQTTMessagesProcessed *prometheus.CounterVec
	MQTTProcessingErrors *prometheus.CounterVec

	// Business metrics
	PlantsMonitored       prometheus.Gauge
	ActiveAlerts          prometheus.Gauge
	SensorReadingsTotal   *prometheus.CounterVec
	HealthAssessmentsTotal prometheus.Counter
}

// NewMetrics creates and registers Prometheus metrics
func NewMetrics(cfg config.MetricsConfig) *Metrics {
	namespace := cfg.Namespace

	m := &Metrics{
		HTTPRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "http_requests_total",
				Help:      "Total number of HTTP requests",
			},
			[]string{"method", "path", "status"},
		),
		HTTPRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "http_request_duration_seconds",
				Help:      "HTTP request latencies in seconds",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),
		MQTTMessagesReceived: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "mqtt_messages_received_total",
				Help:      "Total number of MQTT messages received",
			},
			[]string{"topic"},
		),
		MQTTMessagesProcessed: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "mqtt_messages_processed_total",
				Help:      "Total number of MQTT messages processed successfully",
			},
			[]string{"topic"},
		),
		MQTTProcessingErrors: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "mqtt_processing_errors_total",
				Help:      "Total number of MQTT message processing errors",
			},
			[]string{"topic", "error_type"},
		),
		PlantsMonitored: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "plants_monitored",
				Help:      "Number of plants currently being monitored",
			},
		),
		ActiveAlerts: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "active_alerts",
				Help:      "Number of active alerts",
			},
		),
		SensorReadingsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "sensor_readings_total",
				Help:      "Total number of sensor readings recorded",
			},
			[]string{"plant_id", "sensor_type"},
		),
		HealthAssessmentsTotal: prometheus.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "health_assessments_total",
				Help:      "Total number of health assessments generated",
			},
		),
	}

	// Register all metrics
	prometheus.MustRegister(
		m.HTTPRequestsTotal,
		m.HTTPRequestDuration,
		m.MQTTMessagesReceived,
		m.MQTTMessagesProcessed,
		m.MQTTProcessingErrors,
		m.PlantsMonitored,
		m.ActiveAlerts,
		m.SensorReadingsTotal,
		m.HealthAssessmentsTotal,
	)

	return m
}

// Handler returns an HTTP handler for metrics endpoint
func (m *Metrics) Handler() http.Handler {
	return promhttp.Handler()
}

// StartMetricsServer starts a metrics server on the specified port
func StartMetricsServer(cfg config.MetricsConfig, metrics *Metrics) error {
	if !cfg.Enabled {
		return nil
	}

	mux := http.NewServeMux()
	mux.Handle(cfg.Path, metrics.Handler())

	addr := fmt.Sprintf(":%d", cfg.Port)
	return http.ListenAndServe(addr, mux)
}

