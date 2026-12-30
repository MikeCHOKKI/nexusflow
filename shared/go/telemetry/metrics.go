package telemetry

import (
	"context"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// The Python and PHP services expose the same two metrics, with the same labels.
// The histogram counts requests, so it also gives the rate and the errors.
var (
	requests = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "nexusflow_request_duration_seconds",
		Help: "Duration of the requests handled by the service.",
	}, []string{"operation", "code"})

	dependencyUp = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "nexusflow_dependency_up",
		Help: "1 if the dependency answers, 0 otherwise.",
	}, []string{"dependency"})
)

// record logs and measures a finished request.
func record(ctx context.Context, start time.Time, operation, code string, failed bool, fields ...any) {
	elapsed := time.Since(start)
	requests.WithLabelValues(operation, code).Observe(elapsed.Seconds())

	level := slog.LevelInfo
	if failed {
		level = slog.LevelError
	}
	slog.Log(ctx, level, "request", append([]any{
		"operation", operation,
		"code", code,
		"duration_ms", elapsed.Milliseconds(),
	}, fields...)...)
}
