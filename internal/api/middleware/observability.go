package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/syncrules/backend/internal/observability"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"
)

// ObservabilityMiddleware wraps handlers with observability (tracing, metrics, logging)
func ObservabilityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Get request ID from context
		requestID := r.Context().Value(RequestIDKey)
		requestIDStr := "unknown"
		if id, ok := requestID.(string); ok && id != "" {
			requestIDStr = id
		}

		// Get user ID from context
		userID := r.Context().Value(UserIDKey)
		userIDStr := "anonymous"
		if uid, ok := userID.(uuid.UUID); ok && uid != uuid.Nil {
			userIDStr = uid.String()
		}

		// Create logger with context
		logger := observability.Logger.With(
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("request_id", requestIDStr),
			zap.String("user_id", userIDStr),
			zap.String("remote_addr", r.RemoteAddr),
		)

		// Start span
		ctx, span := observability.StartSpan(
			r.Context(),
			"http.request",
			attribute.String("http.method", r.Method),
			attribute.String("http.path", r.URL.Path),
			attribute.String("http.request_id", requestIDStr),
			attribute.String("http.user_id", userIDStr),
		)

		// Update request context
		r = r.WithContext(ctx)

		// Wrap response writer to capture status code
		ww := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Increment in-flight requests
		observability.HTTPRequestInFlight.Inc()
		defer observability.HTTPRequestInFlight.Dec()

		// Log request start
		logger.Info("Request started")

		// Execute handler
		next.ServeHTTP(ww, r)

		// Calculate duration
		duration := time.Since(start)
		statusCode := strconv.Itoa(ww.statusCode)

		// Record metrics
		observability.HTTPRequestDuration.WithLabelValues(
			r.Method,
			r.URL.Path,
			statusCode,
		).Observe(duration.Seconds())

		observability.HTTPRequestTotal.WithLabelValues(
			r.Method,
			r.URL.Path,
			statusCode,
		).Inc()

		// Add span attributes
		span.SetAttributes(
			attribute.Int("http.status_code", ww.statusCode),
			attribute.Float64("http.duration_ms", float64(duration.Milliseconds())),
		)

		// Record error if status >= 400
		if ww.statusCode >= 400 {
			if span.IsRecording() {
				span.SetStatus(codes.Error, "HTTP error")
			}
			logger.Error("Request failed",
				zap.Int("status_code", ww.statusCode),
				zap.Duration("duration", duration),
			)
		} else {
			logger.Info("Request completed",
				zap.Int("status_code", ww.statusCode),
				zap.Duration("duration", duration),
			)
		}

		// End span
		span.End()
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// OTelHTTPHandler wraps handler with OpenTelemetry HTTP instrumentation
func OTelHTTPHandler(handler http.Handler, operation string) http.Handler {
	return otelhttp.NewHandler(
		handler,
		operation,
		otelhttp.WithSpanNameFormatter(func(operation string, r *http.Request) string {
			return operation + " " + r.Method + " " + r.URL.Path
		}),
	)
}
