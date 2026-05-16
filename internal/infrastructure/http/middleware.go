package http

import (
	"net/http"
	"time"

	"github.com/lditzel94/plant-monitoring/internal/infrastructure/observability"
)

// loggingMiddleware logs HTTP requests
func loggingMiddleware(logger *observability.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			ww := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(ww, r)

			logger.Info("http request",
				observability.String("method", r.Method),
				observability.String("path", r.URL.Path),
				observability.Int("status", ww.statusCode),
				observability.Duration("duration", time.Since(start)),
			)
		})
	}
}

// metricsMiddleware records HTTP metrics
func metricsMiddleware(metrics *observability.Metrics) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			ww := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(ww, r)

			duration := time.Since(start).Seconds()

			// Record metrics
			if metrics != nil {
				metrics.HTTPRequestsTotal.WithLabelValues(
					r.Method,
					r.URL.Path,
					http.StatusText(ww.statusCode),
				).Inc()

				metrics.HTTPRequestDuration.WithLabelValues(
					r.Method,
					r.URL.Path,
				).Observe(duration)
			}
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

