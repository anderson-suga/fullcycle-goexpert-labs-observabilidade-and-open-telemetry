package telemetry

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.38.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// InitTracer initializes OpenTelemetry tracing and returns a shutdown function and an error.
func InitTracer(serviceName, otlpEndpoint string) (func(context.Context) error, error) {
	// Initialize context
    ctx := context.Background()

	// Create resource with service name
    res, err := resource.New(ctx, resource.WithAttributes(semconv.ServiceName(serviceName)))
    if err != nil {
        return nil, fmt.Errorf("failed to create resource: %w", err)
    }

    // Create gRPC client (lazy connection). Contexts control RPCs, not client creation.
    conn, err := grpc.NewClient(otlpEndpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
    
	// Handle connection error
    if err != nil {
        return nil, fmt.Errorf("failed to dial OTLP endpoint %s: %w", otlpEndpoint, err)
    }

	// Create trace exporter
    traceExporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithGRPCConn(conn))
    if err != nil {
        return nil, fmt.Errorf("failed to create trace exporter: %w", err)
    }

	// Create tracer provider
    tp := trace.NewTracerProvider(
        trace.WithSampler(trace.AlwaysSample()),
        trace.WithResource(res),
        trace.WithSpanProcessor(trace.NewBatchSpanProcessor(traceExporter)),
    )

	// Set global tracer provider
    otel.SetTracerProvider(tp)
	
	// Set global propagator
    otel.SetTextMapPropagator(propagation.TraceContext{})

    return tp.Shutdown, nil
}
