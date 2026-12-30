// ─── Router ────────────────────────────────────────────────────
package main

import (
	"net/http"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/config"
	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/handler"
	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/middleware"
	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
)

// newRouter assembles the full router with all routes and middleware.
func newRouter(cfg *config.Config, clients *client.Clients, rdb *redis.Client) *mux.Router {
	r := mux.NewRouter()

	// ── Global middleware ──────────────────────────────────────
	// First, so that refused and unknown requests are logged too.
	observe := telemetry.Observe(routePattern)
	r.Use(observe)
	r.NotFoundHandler = observe(http.NotFoundHandler())
	r.MethodNotAllowedHandler = observe(http.HandlerFunc(methodNotAllowed))
	r.Use(middleware.RateLimit(rdb, middleware.NewClientIP(cfg.TrustedProxy)))
	r.Use(corsMiddleware)

	// ── Handlers ───────────────────────────────────────────────
	services := handler.NewServiceProbe(cfg.ServicesHealth)
	healthH := handler.NewHealthHandler(services)
	authH := handler.NewAuthHandler(clients)
	catalogH := handler.NewCatalogHandler(clients)
	orderH := handler.NewOrderHandler(cfg.OrderServiceAddr)
	paymentH := handler.NewPaymentHandler(clients, rdb, cfg.OrderServiceAddr)
	usersH := handler.NewUsersHandler(clients)
	dashboardH := handler.NewDashboardHandler(clients, cfg.OrderServiceAddr, services)

	// ── Routes ─────────────────────────────────────────────────

	// Health — no auth required.
	r.HandleFunc("/health", healthH.Check).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/api/v1/health", healthH.Check).Methods(http.MethodGet, http.MethodOptions)

	// Auth — public.
	auth := r.PathPrefix("/api/v1/auth").Subrouter()
	auth.HandleFunc("/register", authH.Register).Methods(http.MethodPost)
	auth.HandleFunc("/login", authH.Login).Methods(http.MethodPost)

	// Auth-protected routes.
	protected := r.PathPrefix("/api/v1").Subrouter()
	protected.Use(middleware.Auth(clients), handler.RequireUUID)
	admin := middleware.RequireAdmin

	// Auth me
	protected.HandleFunc("/auth/me", authH.Me).Methods(http.MethodGet)

	// Catalog
	protected.HandleFunc("/products", catalogH.ListProducts).Methods(http.MethodGet)
	protected.HandleFunc("/products/{id}", catalogH.GetProduct).Methods(http.MethodGet)
	protected.Handle("/products", admin(catalogH.CreateProduct)).Methods(http.MethodPost)
	protected.Handle("/products/{id}", admin(catalogH.UpdateProduct)).Methods(http.MethodPut)
	protected.Handle("/products/{id}", admin(catalogH.DeleteProduct)).Methods(http.MethodDelete)

	// Orders
	protected.HandleFunc("/orders", orderH.CreateOrder).Methods(http.MethodPost)
	protected.HandleFunc("/orders", orderH.ListOrders).Methods(http.MethodGet)
	protected.HandleFunc("/orders/{id}", orderH.GetOrder).Methods(http.MethodGet)
	protected.Handle("/orders/{id}/status", admin(orderH.UpdateOrderStatus)).Methods(http.MethodPut)

	// Payments
	protected.HandleFunc("/payments", paymentH.ProcessPayment).Methods(http.MethodPost)
	protected.HandleFunc("/payments", paymentH.ListPayments).Methods(http.MethodGet)
	protected.HandleFunc("/payments/{id}", paymentH.GetPayment).Methods(http.MethodGet)
	protected.Handle("/payments/{id}/refund", admin(paymentH.RefundPayment)).Methods(http.MethodPost)

	// Users (admin)
	protected.Handle("/users", admin(usersH.ListUsers)).Methods(http.MethodGet)
	protected.Handle("/users/{id}", admin(usersH.GetUser)).Methods(http.MethodGet)
	protected.Handle("/users/{id}/toggle-status", admin(usersH.ToggleStatus)).Methods(http.MethodPatch)

	// Dashboard (admin)
	protected.Handle("/dashboard/stats", admin(dashboardH.Stats)).Methods(http.MethodGet)

	return r
}

// corsMiddleware handles CORS headers.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// routePattern returns "/api/v1/orders/{id}" for any order.
func routePattern(r *http.Request) string {
	if route := mux.CurrentRoute(r); route != nil {
		if pattern, err := route.GetPathTemplate(); err == nil {
			return pattern
		}
	}
	return "unknown"
}

func methodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusMethodNotAllowed)
}
