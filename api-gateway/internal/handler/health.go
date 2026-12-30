// ─── Health of the whole system ────────────────────────────────
package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
)

// ServiceState is what a service says about itself, or "down" if it is silent.
type ServiceState struct {
	Name      string   `json:"name"`
	Status    string   `json:"status"` // "up" | "degraded" | "down"
	LatencyMs int64    `json:"latencyMs"`
	Missing   []string `json:"missing"` // dependencies that do not answer
}

// ServiceProbe asks each service for its state.
type ServiceProbe struct {
	names, urls []string
	http        http.Client
}

// NewServiceProbe reads "name=url,name=url". The services keep this order.
func NewServiceProbe(targets string) *ServiceProbe {
	// A service checks its dependencies in 2 s at worst before it answers.
	p := &ServiceProbe{http: http.Client{Timeout: 3 * time.Second}}
	for _, target := range strings.Split(targets, ",") {
		if name, url, ok := strings.Cut(strings.TrimSpace(target), "="); ok {
			p.names = append(p.names, name)
			p.urls = append(p.urls, url)
		}
	}
	return p
}

// States asks all the services at the same time.
func (p *ServiceProbe) States(ctx context.Context) []ServiceState {
	states := make([]ServiceState, len(p.names))
	var wg sync.WaitGroup
	for i, name := range p.names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			states[i] = p.ask(ctx, p.urls[i])
			states[i].Name = name
			states[i].LatencyMs = time.Since(start).Milliseconds()
		}()
	}
	wg.Wait()
	return states
}

func (p *ServiceProbe) ask(ctx context.Context, url string) ServiceState {
	silent := ServiceState{Status: "down", Missing: []string{}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return silent
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return silent
	}
	defer resp.Body.Close()
	var health telemetry.Health
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil || health.Status == "" {
		return silent
	}
	state := ServiceState{Status: health.Status, Missing: []string{}}
	for name, status := range health.Dependencies {
		if status != "up" {
			state.Missing = append(state.Missing, name)
		}
	}
	sort.Strings(state.Missing)
	return state
}

// HealthHandler exposes the public /health endpoint.
type HealthHandler struct{ services *ServiceProbe }

func NewHealthHandler(services *ServiceProbe) *HealthHandler {
	return &HealthHandler{services: services}
}

// Check responds to GET /health. It is public, so it does not say which
// dependency is missing: the dashboard does, for administrators.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	overall := "up"
	services := map[string]string{}
	for _, state := range h.services.States(r.Context()) {
		services[state.Name] = state.Status
		if state.Status != "up" {
			overall = "degraded"
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": overall, "services": services})
}
