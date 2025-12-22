package observability

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/jaeger"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

var (
	// Tracer is the global tracer instance
	Tracer trace.Tracer
)

// InitTracing initializes OpenTelemetry tracing with OTLP exporter (via Collector) or Jaeger direct
func InitTracing(serviceName string, jaegerURL string, otlpEndpoint string, otlpInsecure bool) (func(), error) {
	// Create resource
	res, err := resource.New(
		context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion("1.0.0"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	var exp tracesdk.SpanExporter

	// Prefer OTLP Collector if endpoint is provided
	if otlpEndpoint != "" {
		// Use OTLP HTTP exporter (goes to OpenTelemetry Collector)
		opts := []otlptracehttp.Option{
			otlptracehttp.WithEndpoint(otlpEndpoint),
		}
		if otlpInsecure {
			opts = append(opts, otlptracehttp.WithInsecure())
		}

		client := otlptracehttp.NewClient(opts...)
		exp, err = otlptrace.New(context.Background(), client)
		if err != nil {
			return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
		}

		if Logger != nil {
			Logger.Info("Using OTLP exporter",
				zap.String("endpoint", otlpEndpoint),
				zap.Bool("insecure", otlpInsecure),
			)
		}
	} else if jaegerURL != "" {
		// Fallback to direct Jaeger exporter
		exp, err = jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(jaegerURL)))
		if err != nil {
			return nil, fmt.Errorf("failed to create jaeger exporter: %w", err)
		}

		if Logger != nil {
			Logger.Info("Using Jaeger direct exporter", zap.String("url", jaegerURL))
		}
	} else {
		// No exporter configured, use no-op tracer
		if Logger != nil {
			Logger.Warn("No tracing exporter configured, using no-op tracer")
		}
		Tracer = trace.NewNoopTracerProvider().Tracer(serviceName)
		return func() {}, nil
	}

	// Create tracer provider with batch processor
	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp,
			tracesdk.WithBatchTimeout(5*time.Second),
			tracesdk.WithMaxExportBatchSize(512),
		),
		tracesdk.WithResource(res),
		tracesdk.WithSampler(tracesdk.AlwaysSample()),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tp)

	// Set global propagator
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Create tracer
	Tracer = tp.Tracer(serviceName)

	if Logger != nil {
		Logger.Info("Tracing initialized successfully",
			zap.String("service", serviceName),
		)
	}

	// Return cleanup function
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := tp.Shutdown(ctx); err != nil {
			if Logger != nil {
				Logger.Error("Error shutting down tracer provider", zap.Error(err))
			}
		} else if Logger != nil {
			Logger.Info("Tracer provider shut down successfully")
		}
	}, nil
}

// InitMetrics initializes Prometheus metrics exporter
func InitMetrics(serviceName string) (*metric.MeterProvider, error) {
	// Create Prometheus exporter
	exporter, err := prometheus.New()
	if err != nil {
		return nil, fmt.Errorf("failed to create prometheus exporter: %w", err)
	}

	// Create resource
	res, err := resource.New(
		context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create meter provider
	mp := metric.NewMeterProvider(
		metric.WithResource(res),
		metric.WithReader(exporter),
	)

	// Set global meter provider
	otel.SetMeterProvider(mp)

	return mp, nil
}

// StartSpan starts a new span with the given name and attributes
func StartSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return Tracer.Start(ctx, name, trace.WithAttributes(attrs...))
}

// SpanFromContext gets the current span from context
func SpanFromContext(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}

// AddSpanAttributes adds attributes to the current span
func AddSpanAttributes(ctx context.Context, attrs ...attribute.KeyValue) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attrs...)
}

// RecordSpanError records an error in the current span
func RecordSpanError(ctx context.Context, err error) {
	span := trace.SpanFromContext(ctx)
	if span.IsRecording() {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
}

// GetTraceID returns the trace ID from context
func GetTraceID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		return span.SpanContext().TraceID().String()
	}
	return ""
}

// GetSpanID returns the span ID from context
func GetSpanID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		return span.SpanContext().SpanID().String()
	}
	return ""
}
