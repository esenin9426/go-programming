package obs

import (
	"context"
	"errors"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

// NewExporter выбирает, куда отправлять спаны:
//   - "otlp" — коллектор OpenTelemetry, Jaeger, Tempo; адрес берётся из
//     стандартной переменной OTEL_EXPORTER_OTLP_ENDPOINT (по умолчанию localhost:4317);
//   - "stdout" — JSON в stderr, для отладки без инфраструктуры;
//   - "none" — трейсы не нужны.
func NewExporter(ctx context.Context, kind string) (sdktrace.SpanExporter, error) {
	switch kind {
	case "otlp":
		return otlptracegrpc.New(ctx) // настройки — из переменных OTEL_EXPORTER_OTLP_*
	case "stdout":
		return stdouttrace.New(stdouttrace.WithWriter(os.Stderr))
	case "none", "":
		return nil, nil
	}
	return nil, errors.New("obs: неизвестный экспортёр " + kind)
}

// SetupTracing настраивает глобальный TracerProvider и формат передачи
// контекста между сервисами (W3C traceparent). Возвращает функцию, которую
// нужно вызвать при остановке: она отправит спаны, которые ещё в буфере.
//
// ratio — доля трейсов, которые сохраняются (1 — все). Решение принимает
// первый сервис на пути запроса, остальные следуют ему (ParentBased): иначе
// трейсы были бы с дырами.
func SetupTracing(ctx context.Context, service, version string, exp sdktrace.SpanExporter, ratio float64) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))
	if exp == nil {
		return func(context.Context) error { return nil }, nil
	}
	res, err := resource.Merge(resource.Default(), resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(service),
		semconv.ServiceVersion(version),
	))
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp), // спаны уходят пачками в фоне, а не на каждый вызов
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))),
	)
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}
