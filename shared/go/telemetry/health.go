package telemetry

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Dependency is something the service needs to answer.
type Dependency struct {
	Name     string
	Optional bool // the service still does its work without it
	Check    func(context.Context) error
}

// Health is the state of a service, as it judges it itself.
type Health struct {
	Service      string            `json:"service"`
	Status       string            `json:"status"` // "up" | "degraded" | "down"
	Dependencies map[string]string `json:"dependencies"`
}

// checkTimeout is short: a dependency that takes longer is of no use to anyone.
const checkTimeout = time.Second

// ServeMonitoring opens the internal port that answers /health and /metrics. It
// is separate from the public port: this information is not for customers.
func ServeMonitoring(addr, service string, dependencies ...Dependency) {
	go func() {
		Fatal("monitoring port closed", http.ListenAndServe(addr, monitoring(service, dependencies)))
	}()
}

func monitoring(service string, dependencies []Dependency) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		health := check(r.Context(), service, dependencies)
		w.Header().Set("Content-Type", "application/json")
		if health.Status == "down" {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		json.NewEncoder(w).Encode(health)
	})
	metrics := promhttp.Handler()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		check(r.Context(), service, dependencies) // refreshes nexusflow_dependency_up
		metrics.ServeHTTP(w, r)
	})
	return mux
}

// check asks every dependency at the same time.
func check(ctx context.Context, service string, dependencies []Dependency) Health {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	errs := make([]error, len(dependencies))
	var wg sync.WaitGroup
	for i, dependency := range dependencies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = dependency.Check(ctx)
		}()
	}
	wg.Wait()

	health := Health{Service: service, Status: "up", Dependencies: map[string]string{}}
	for i, dependency := range dependencies {
		if errs[i] == nil {
			health.Dependencies[dependency.Name] = "up"
			dependencyUp.WithLabelValues(dependency.Name).Set(1)
			continue
		}
		health.Dependencies[dependency.Name] = "down"
		dependencyUp.WithLabelValues(dependency.Name).Set(0)
		if !dependency.Optional {
			health.Status = "down"
		} else if health.Status == "up" {
			health.Status = "degraded"
		}
	}
	return health
}
