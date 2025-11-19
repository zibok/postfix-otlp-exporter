package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/zibok/postfix-otlp-exporter/internal/otelexporter"
	"github.com/zibok/postfix-otlp-exporter/internal/postfixmetrics"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

func main() {
	if err := otelexporter.SetupOtelSDK(context.Background()); err != nil {
		panic(err)
	}

	meter := otel.Meter("ecrannoir.fr/postfix")

	mailQueueSizeGauge, err := meter.Int64Gauge(
		"mailqueue.size",
		metric.WithDescription("Mail queue size"),
		metric.WithUnit("message"),
	)

	if err != nil {
		panic(err)
	}

	metricsFetcher := postfixmetrics.NewFetcher()

	ctx := context.Background()

	for {
		metrics, err := metricsFetcher.FetchMetrics()

		if err != nil {
			log.Fatalln(err)
		}

		fmt.Printf("Metrics result: %v", metrics)

		mailQueueSizeGauge.Record(ctx, int64(metrics.MailQueueLength))

		time.Sleep(30 * time.Second)
	}
}
