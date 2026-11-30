package observabilidad

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Mandar las métricas cada 10 segundos
// Así se tienen los suficientes datos cada minuto
const intervaloMetricas = 10 * time.Second

// Configurar trazas, métricas y logs del proceso y regresar la función que las apaga
// El destino sale de OTEL_EXPORTER_OTLP_ENDPOINT
func Iniciar(ctx context.Context, servicio, instancia string) (func(context.Context) error, error) {
	// Etiquetar cada span, métrica y log con el servicio y el pod que los generaron
	recurso := resource.NewSchemaless(
		attribute.String("service.name", servicio),
		attribute.String("service.instance.id", instancia),
	)

	// Mandar los spans al colector por OTLP sobre gRPC
	expTrazas, err := otlptracegrpc.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el exportador de trazas: %w", err)
	}

	// Juntar los spans y mandarlos en lotes
	trazas := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(expTrazas),
		sdktrace.WithResource(recurso),
	)

	// Mandar las métricas al mismo colector
	expMetricas, err := otlpmetricgrpc.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el exportador de métricas: %w", err)
	}

	// Leer todos los contadores cada cierto tiempo y mandarlos
	metricas := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(expMetricas, sdkmetric.WithInterval(intervaloMetricas))),
		sdkmetric.WithResource(recurso),
	)

	// Mandar los logs al mismo colector, también en lotes
	expLogs, err := otlploggrpc.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el exportador de logs: %w", err)
	}

	logs := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(expLogs)),
		sdklog.WithResource(recurso),
	)

	// Escribir cada log en la terminal y en Loki; log.Printf también pasa por aquí
	slog.SetDefault(slog.New(slog.NewMultiHandler(
		slog.NewTextHandler(os.Stdout, nil),
		otelslog.NewHandler(servicio, otelslog.WithLoggerProvider(logs)),
	)))

	// Registrar los proveedores y el text map propagator
	otel.SetTracerProvider(trazas)
	otel.SetMeterProvider(metricas)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	// Apagar los tres, aunque uno falle
	apagar := func(ctx context.Context) error {
		return errors.Join(trazas.Shutdown(ctx), metricas.Shutdown(ctx), logs.Shutdown(ctx))
	}

	return apagar, nil
}
