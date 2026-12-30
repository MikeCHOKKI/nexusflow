// ─── Order Handlers ────────────────────────────────────────────
package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/middleware"
	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
	"github.com/gorilla/mux"
)

// unwrapPHPResponse extracts the "data" field from a PHP service response
// (which wraps everything in {"success":true, "data": ...}) to avoid double-wrapping
// when the gateway adds its own envelope via writeJSON/writeSuccess.
func unwrapPHPResponse(result map[string]interface{}) interface{} {
	if data, ok := result["data"]; ok {
		return data
	}
	return result
}

// OrderHandler exposes order endpoints over REST (Order Service is PHP/HTTP).
type OrderHandler struct {
	orderAddr string
}

func NewOrderHandler(orderAddr string) *OrderHandler {
	return &OrderHandler{orderAddr: orderAddr}
}

func (h *OrderHandler) restURL(path string) string {
	return fmt.Sprintf("http://%s%s", h.orderAddr, path)
}

// orderHTTP leaves the order service the time to wait for the catalog (5 s).
var orderHTTP = &http.Client{Timeout: 8 * time.Second, Transport: telemetry.Transport{}}

// send changes something in the order service. The change goes on if the caller
// hangs up: half-done, it would leave a payment without its order.
func (h *OrderHandler) send(ctx context.Context, method, path string, body any) (*http.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(context.WithoutCancel(ctx), method, h.restURL(path), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return orderHTTP.Do(req)
}

// POST /api/v1/orders
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// Seuls le produit et la quantité sont transmis : le nom, le prix et la
	// devise viennent du catalogue, l'identité vient du jeton.
	var body struct {
		Items []struct {
			ProductID string `json:"product_id"`
			Quantity  int    `json:"quantity"`
		} `json:"items"`
		ShippingAddress string `json:"shipping_address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	resp, err := h.send(r.Context(), http.MethodPost, "/orders", map[string]interface{}{
		"items":            body.Items,
		"shipping_address": body.ShippingAddress,
		"user_id":          middleware.UserIDFromContext(r.Context()),
		"customer_email":   middleware.UserEmailFromContext(r.Context()),
		"customer_name":    middleware.UserNameFromContext(r.Context()),
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, "order service unavailable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	relayOrderResponse(w, resp)
}

// GET /api/v1/orders — a customer only sees their own orders.
func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	query := ownerFilter(r)
	for _, name := range []string{"page", "limit", "status"} {
		if v := r.URL.Query().Get(name); v != "" {
			query.Set(name, v)
		}
	}
	h.get(w, r, "/orders?"+query.Encode())
}

// GET /api/v1/orders/{id}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	h.get(w, r, "/orders/"+url.PathEscape(mux.Vars(r)["id"])+"?"+ownerFilter(r).Encode())
}

// read asks the order service for something.
func (h *OrderHandler) read(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.restURL(path), nil)
	if err != nil {
		return nil, err
	}
	return orderHTTP.Do(req)
}

func (h *OrderHandler) get(w http.ResponseWriter, r *http.Request, path string) {
	resp, err := h.read(r.Context(), path)
	if err != nil {
		writeError(w, http.StatusBadGateway, "order service unavailable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	relayOrderResponse(w, resp)
}

// ownerFilter limits a search to the caller, unless they are an administrator.
func ownerFilter(r *http.Request) url.Values {
	query := url.Values{}
	if !middleware.IsAdmin(r.Context()) {
		query.Set("user_id", middleware.UserIDFromContext(r.Context()))
	}
	return query
}

// relayOrderResponse forwards the answer of the PHP service in our own envelope.
func relayOrderResponse(w http.ResponseWriter, resp *http.Response) {
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		writeError(w, http.StatusBadGateway, "unreadable answer from order service")
		return
	}
	if resp.StatusCode >= 400 {
		msg, _ := result["error"].(string)
		writeError(w, resp.StatusCode, msg)
		return
	}
	writeSuccess(w, resp.StatusCode, unwrapPHPResponse(result))
}

// PUT /api/v1/orders/{id}/status
func (h *OrderHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	resp, err := h.send(r.Context(), http.MethodPut, "/orders/"+url.PathEscape(id)+"/status", body)
	if err != nil {
		writeError(w, http.StatusBadGateway, "order service unavailable: "+err.Error())
		return
	}
	defer resp.Body.Close()

	relayOrderResponse(w, resp)
}
