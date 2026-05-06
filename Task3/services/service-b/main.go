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

func getCalculationURL() string {
    url := os.Getenv("CALCULATION_SERVICE_URL")
    if url == "" {
        url = "http://localhost:8081" // дефолт для локального запуска
    }
    return url
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("order-service")
	ctx, span := tracer.Start(r.Context(), "create-order") // вот откуда ctx
	defer span.End()

	service_a_url := getCalculationURL()
	req, err := http.NewRequestWithContext(ctx, "GET", service_a_url, nil)
	if err != nil {
		http.Error(w, "failed to create request", http.StatusInternalServerError)
		return
	}

	client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "failed to call calculation service", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var calcResult map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&calcResult)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"order_id": "order-123",
		"status":   "PRICE_CALCULATED",
		"price":    calcResult["price"],
		"currency": calcResult["currency"],
	})
}

func main() {
    ctx := context.Background() // вот откуда берётся ctx

    tp, err := initTracer(ctx)
    if err != nil {
        log.Fatal(err)
    }
    defer tp.Shutdown(ctx)

    http.Handle("/", otelhttp.NewHandler(http.HandlerFunc(orderHandler), "order"))

    fmt.Println("Ordering service running on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
