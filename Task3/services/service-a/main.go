package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func initTracer(ctx context.Context) (*sdktrace.TracerProvider, error) {
	endpoint := os.Getenv("JAEGER_ENDPOINT")
    if endpoint == "" {
        endpoint = "localhost:4317" // дефолт для локального запуска
    }
	exporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint(endpoint),
        otlptracegrpc.WithInsecure(),
    )
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	return tp, nil
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("calculation-service")

	// Продолжаем трейс из входящего запроса (не создаём новый)
	_, span := tracer.Start(r.Context(), "calculate-price")
	defer span.End()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"price":    1500,
		"currency": "RUB",
	})
}

func main() {
    ctx := context.Background() // вот откуда берётся ctx

    tp, err := initTracer(ctx)
    if err != nil {
        log.Fatal(err)
    }
    defer tp.Shutdown(ctx)

    http.Handle("/", otelhttp.NewHandler(http.HandlerFunc(calculateHandler), "calculate"))

    fmt.Println("Calculation service running on :8081")
    log.Fatal(http.ListenAndServe(":8081", nil))
}
