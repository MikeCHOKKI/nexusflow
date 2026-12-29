// ─── Order Handlers ────────────────────────────────────────────
package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/middleware"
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

	data, _ := json.Marshal(map[string]interface{}{
		"items":            body.Items,
		"shipping_address": body.ShippingAddress,
		"user_id":          middleware.UserIDFromContext(r.Context()),
		"customer_email":   middleware.UserEmailFromContext(r.Context()),
		"customer_name":    middleware.UserNameFromContext(r.Context()),
	})
	resp, err := http.Post(h.restURL("/orders"), "application/json", bytes.NewReader(data))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create order: "+err.Error())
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
	h.get(w, "/orders?"+query.Encode())
}

// GET /api/v1/orders/{id}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	h.get(w, "/orders/"+url.PathEscape(mux.Vars(r)["id"])+"?"+ownerFilter(r).Encode())
}

func (h *OrderHandler) get(w http.ResponseWriter, path string) {
	resp, err := http.Get(h.restURL(path))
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

	data, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPut, h.restURL("/orders/"+url.PathEscape(id)+"/status"), bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update order status: "+err.Error())
		return
	}
	defer resp.Body.Close()

	relayOrderResponse(w, resp)
}
