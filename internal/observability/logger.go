package observability

import (
	"context"
	"os"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type contextKey string

var (
	// Logger is the global logger instance
	Logger *zap.Logger

	// Service metadata for all logs
	serviceName    string
	environment    string
	serviceVersion string
)

// InitLogger initializes the structured logger with standard fields
// service: service name (e.g., "syncrules-backend")
// version: application version (e.g., "1.0.0")
// level: log level (debug, info, warn, error)
// env: environment (development, staging, production)
func InitLogger(service, version, level, env string) error {
	// Store metadata for context-aware logging
	serviceName = service
	environment = env
	serviceVersion = version

	var zapLevel zapcore.Level
	switch level {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "info":
		zapLevel = zapcore.InfoLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	default:
		zapLevel = zapcore.InfoLevel
	}

	// Configure encoder based on environment
	var encoderConfig zapcore.EncoderConfig
	if env == "production" {
		encoderConfig = zap.NewProductionEncoderConfig()
		encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		encoderConfig = zap.NewDevelopmentEncoderConfig()
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	// Create encoder
	var encoder zapcore.Encoder
	if env == "production" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// Create core
	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(os.Stdout),
		zapLevel,
	)

	// Create logger with standard fields and options
	Logger = zap.New(core,
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
		zap.AddCallerSkip(1),
	).With(
		zap.String("service", service),
		zap.String("environment", env),
		zap.String("version", version),
	)

	// Replace global logger
	zap.ReplaceGlobals(Logger)

	return nil
}

// Sync flushes any buffered log entries
func Sync() error {
	if Logger != nil {
		return Logger.Sync()
	}
	return nil
}

// FromContext creates a logger with context fields (request_id, trace_id, span_id)
// This is the recommended way to log in handlers and services
func FromContext(ctx context.Context) *zap.Logger {
	if Logger == nil {
		// Fallback to no-op logger if not initialized
		return zap.NewNop()
	}

	logger := Logger

	// Extract request_id from context (try both string key and typed key for compatibility)
	var requestID string
	if id, ok := ctx.Value("request_id").(string); ok && id != "" {
		requestID = id
	} else if id, ok := ctx.Value(contextKey("requestID")).(string); ok && id != "" {
		requestID = id
	}
	if requestID != "" {
		logger = logger.With(zap.String("request_id", requestID))
	}

	// Extract trace_id and span_id from OpenTelemetry context
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		traceID := span.SpanContext().TraceID().String()
		spanID := span.SpanContext().SpanID().String()
		if traceID != "" {
			logger = logger.With(zap.String("trace_id", traceID))
		}
		if spanID != "" {
			logger = logger.With(zap.String("span_id", spanID))
		}
	}

	return logger
}

// WithRequestID adds request ID to logger (legacy support)
func WithRequestID(requestID string) *zap.Logger {
	if Logger == nil {
		return zap.NewNop()
	}
	return Logger.With(zap.String("request_id", requestID))
}

// WithUserID adds user ID to logger
func WithUserID(userID string) *zap.Logger {
	if Logger == nil {
		return zap.NewNop()
	}
	return Logger.With(zap.String("user_id", userID))
}

// WithTraceID adds trace ID to logger (legacy support)
func WithTraceID(traceID string) *zap.Logger {
	if Logger == nil {
		return zap.NewNop()
	}
	return Logger.With(zap.String("trace_id", traceID))
}

// WithSpanID adds span ID to logger (legacy support)
func WithSpanID(spanID string) *zap.Logger {
	if Logger == nil {
		return zap.NewNop()
	}
	return Logger.With(zap.String("span_id", spanID))
}
