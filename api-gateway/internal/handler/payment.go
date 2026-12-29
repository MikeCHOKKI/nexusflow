// ─── Payment Handlers ──────────────────────────────────────────
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/middleware"
	pb "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
)

// PaymentHandler exposes payment endpoints.
type PaymentHandler struct {
	clients *client.Clients
	rdb     *redis.Client
	orders  *OrderHandler
}

func NewPaymentHandler(clients *client.Clients, rdb *redis.Client, orderAddr string) *PaymentHandler {
	return &PaymentHandler{clients: clients, rdb: rdb, orders: NewOrderHandler(orderAddr)}
}

// POST /api/v1/payments
func (h *PaymentHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	userEmail := middleware.UserEmailFromContext(r.Context())

	var body struct {
		OrderID string `json:"order_id"`
		Method  string `json:"method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	method, ok := pb.PaymentMethod_value[body.Method]
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid payment method: "+body.Method)
		return
	}

	// Le montant est celui de la commande : le client ne le choisit pas.
	order, err := h.orders.findOwn(body.OrderID, userID)
	if errors.Is(err, errOrderNotFound) {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, "order service unavailable: "+err.Error())
		return
	}
	if order.Status == "cancelled" || order.Status == "refunded" {
		writeError(w, http.StatusConflict, "order is "+order.Status)
		return
	}

	resp, err := h.clients.Payment.ProcessPayment(r.Context(), &pb.ProcessPaymentRequest{
		OrderId:  order.ID,
		UserId:   userID,
		Amount:   order.TotalAmount,
		Currency: order.Currency,
		Method:   pb.PaymentMethod(method),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "payment failed: "+err.Error())
		return
	}

	// Publier un événement payment.received sur Redis pour le Notification Service
	if resp.GetPayment() != nil {
		p := resp.GetPayment()
		userName := middleware.UserNameFromContext(r.Context())
		eventData := map[string]interface{}{
			"order_id":       p.OrderId,
			"payment_id":     p.Id,
			"user_id":        userID,
			"customer_email": userEmail,
			"customer_name":  userName,
			"amount":         p.Amount,
			"currency":       p.Currency,
			"payment_method": body.Method,
			"transaction_id": p.TransactionRef,
			"status":         p.Status.String(),
		}

		payload := map[string]interface{}{
			"type":      "payment.received",
			"data":      eventData,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}

		payloadJSON, _ := json.Marshal(payload)
		channel := "nexusflow:notifications"

		if err := h.rdb.Publish(context.Background(), channel, payloadJSON).Err(); err != nil {
			// Non-bloquant : on logge l'erreur mais on ne bloque pas la réponse
			fmt.Printf("[gateway] redis publish payment.received: %v\n", err)
		}
	}

	writeSuccess(w, http.StatusOK, resp)
}

// GET /api/v1/payments/{id}
func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	payment, err := h.clients.Payment.GetPayment(r.Context(), &pb.GetPaymentRequest{
		Id: id,
	})
	if err != nil {
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}
	// Même réponse que pour un paiement inexistant : ne pas révéler qu'il existe.
	if !middleware.IsAdmin(r.Context()) && payment.GetUserId() != middleware.UserIDFromContext(r.Context()) {
		writeError(w, http.StatusNotFound, "payment not found")
		return
	}

	writeSuccess(w, http.StatusOK, payment)
}

// GET /api/v1/payments
func (h *PaymentHandler) ListPayments(w http.ResponseWriter, r *http.Request) {
	page := parseInt(r.URL.Query().Get("page"), 1)
	limit := parseInt(r.URL.Query().Get("limit"), 20)
	statusStr := r.URL.Query().Get("status")

	var status pb.PaymentStatus
	if s, ok := pb.PaymentStatus_value[statusStr]; ok {
		status = pb.PaymentStatus(s)
	}

	// Un client ne voit que ses paiements ; un filtre vide les rendrait tous.
	owner := ""
	if !middleware.IsAdmin(r.Context()) {
		owner = middleware.UserIDFromContext(r.Context())
		if owner == "" {
			writeError(w, http.StatusUnauthorized, "not authenticated")
			return
		}
	}

	resp, err := h.clients.Payment.ListPayments(r.Context(), &pb.ListPaymentsRequest{
		Page:   int32(page),
		Limit:  int32(limit),
		Status: status,
		UserId: owner,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list payments: "+err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, resp)
}

// POST /api/v1/payments/{id}/refund
func (h *PaymentHandler) RefundPayment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var body struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	resp, err := h.clients.Payment.RefundPayment(r.Context(), &pb.RefundPaymentRequest{
		PaymentId: id,
		Reason:    body.Reason,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "refund failed: "+err.Error())
		return
	}

	writeSuccess(w, http.StatusOK, resp)
}
