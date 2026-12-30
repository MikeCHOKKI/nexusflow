// ─── Dashboard Stats Handler ─────────────────────────────────────
package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	pb "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
)

// DashboardHandler exposes aggregated stats for the frontend.
type DashboardHandler struct {
	clients  *client.Clients
	orderURL string
	services *ServiceProbe
}

// NewDashboardHandler creates a handler that queries all services.
func NewDashboardHandler(clients *client.Clients, orderURL string, services *ServiceProbe) *DashboardHandler {
	return &DashboardHandler{clients: clients, orderURL: orderURL, services: services}
}

// dashboardStats holds real figures only: null means that the service owning
// the figure did not answer, so the interface never shows a zero in its place.
type dashboardStats struct {
	TotalProducts *int32          `json:"totalProducts"`
	TotalUsers    *int32          `json:"totalUsers"`
	TotalOrders   *int32          `json:"totalOrders"`
	TotalRevenue  *float64        `json:"totalRevenue"` // completed payments
	OrdersTrend   json.RawMessage `json:"ordersTrend"`
	RecentOrders  json.RawMessage `json:"recentOrders"`
	Services      []ServiceState  `json:"services"`
}

// Stats responds to GET /api/v1/dashboard/stats.
func (h *DashboardHandler) Stats(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Each source fills its own fields, so they can run together.
	var stats dashboardStats
	sources := []struct {
		service string
		load    func(context.Context, *dashboardStats) error
	}{
		{"service-user", h.loadUsers},
		{"service-catalog", h.loadProducts},
		{"service-order", h.loadOrders},
		{"service-payment", h.loadRevenue},
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		stats.Services = h.services.States(ctx)
	}()
	for _, source := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := source.load(ctx, &stats); err != nil {
				slog.WarnContext(ctx, "figures missing from the dashboard", "from", source.service, "error", err)
			}
		}()
	}
	wg.Wait()

	writeJSON(w, http.StatusOK, stats)
}

func (h *DashboardHandler) loadUsers(ctx context.Context, stats *dashboardStats) error {
	resp, err := h.clients.User.ListUsers(ctx, &pb.ListUsersRequest{Limit: 1})
	if err != nil {
		return err
	}
	total := resp.GetPagination().GetTotal()
	stats.TotalUsers = &total
	return nil
}

func (h *DashboardHandler) loadProducts(ctx context.Context, stats *dashboardStats) error {
	resp, err := h.clients.Catalog.ListProducts(ctx, &pb.ListProductsRequest{Limit: 1})
	if err != nil {
		return err
	}
	total := resp.GetPagination().GetTotal()
	stats.TotalProducts = &total
	return nil
}

func (h *DashboardHandler) loadRevenue(ctx context.Context, stats *dashboardStats) error {
	resp, err := h.clients.Payment.ListPayments(ctx, &pb.ListPaymentsRequest{
		Limit:  1,
		Status: pb.PaymentStatus_PAYMENT_COMPLETED,
	})
	if err != nil {
		return err
	}
	total := resp.GetTotalAmount()
	stats.TotalRevenue = &total
	return nil
}

func (h *DashboardHandler) loadOrders(ctx context.Context, stats *dashboardStats) error {
	var totals struct {
		Total int32           `json:"total"`
		ByDay json.RawMessage `json:"by_day"`
	}
	if err := h.getOrders(ctx, "/orders/stats", &totals); err != nil {
		return err
	}
	var recent struct {
		Orders json.RawMessage `json:"orders"`
	}
	if err := h.getOrders(ctx, "/orders?limit=5", &recent); err != nil {
		return err
	}
	stats.TotalOrders = &totals.Total
	stats.OrdersTrend = totals.ByDay
	stats.RecentOrders = recent.Orders
	return nil
}

// getOrders reads the "data" field of an answer of the PHP order service.
func (h *DashboardHandler) getOrders(ctx context.Context, path string, data any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+h.orderURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := orderHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(&struct {
		Data any `json:"data"`
	}{data})
}
