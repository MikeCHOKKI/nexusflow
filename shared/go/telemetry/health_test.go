package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func up(context.Context) error   { return nil }
func down(context.Context) error { return errors.New("connection refused") }
func stuck(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealthTellsWhatIsReallyMissing(t *testing.T) {
	cases := map[string]struct {
		postgres, redis func(context.Context) error
		status          string
		code            int
	}{
		"everything answers":          {up, up, "up", 200},
		"optional dependency missing": {up, down, "degraded", 200},
		"required dependency missing": {down, up, "down", 503},
		"required dependency stuck":   {stuck, down, "down", 503},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			h := monitoring("service-test", []Dependency{
				{Name: "postgres", Check: c.postgres},
				{Name: "redis", Optional: true, Check: c.redis},
			})
			start := time.Now()
			rec := get(h, "/health")
			var health Health
			if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
				t.Fatal(err)
			}
			if rec.Code != c.code || health.Status != c.status || health.Service != "service-test" {
				t.Errorf("got %d %+v", rec.Code, health)
			}
			if elapsed := time.Since(start); elapsed > 2*checkTimeout {
				t.Errorf("answered in %v", elapsed)
			}
		})
	}
}

func TestMetricsCountRequestsAndDependencies(t *testing.T) {
	captureLogs(t)
	for range 2 {
		_, _ = UnaryServer(context.Background(), nil, info, func(context.Context, any) (any, error) {
			return nil, status.Error(codes.Aborted, "again")
		})
	}
	body := get(monitoring("service-test", []Dependency{{Name: "kafka", Check: down}}), "/metrics").Body.String()
	for _, want := range []string{
		`nexusflow_request_duration_seconds_count{code="Aborted",operation="GetPayment"} 2`,
		`nexusflow_dependency_up{dependency="kafka"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s", want)
		}
	}
}
