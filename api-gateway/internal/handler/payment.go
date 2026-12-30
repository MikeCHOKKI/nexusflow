// ─── Payment Handlers ──────────────────────────────────────────
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/middleware"
	pb "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
)

// PaymentHandler exposes payment endpoints.
type PaymentHandler struct {
	payments pb.PaymentServiceClient
	orders   *OrderHandler
	notify   func(ctx context.Context, event string, data map[string]any)
}

func NewPaymentHandler(clients *client.Clients, rdb *redis.Client, orderAddr string) *PaymentHandler {
	return &PaymentHandler{
		payments: clients.Payment,
		orders:   NewOrderHandler(orderAddr),
		notify:   func(ctx context.Context, event string, data map[string]any) { publish(ctx, rdb, event, data) },
	}
}

// publish sends an event to the notification service. A lost event must not
// fail the payment.
func publish(ctx context.Context, rdb *redis.Client, event string, data map[string]any) {
	payload, err := json.Marshal(map[string]any{
		"type":       event,
		"data":       data,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"request_id": telemetry.RequestID(ctx),
	})
	if err == nil {
		err = rdb.Publish(context.WithoutCancel(ctx), "nexusflow:notifications", payload).Err()
	}
	if err != nil {
		slog.WarnContext(ctx, "event not sent, the e-mail is lost", "event", event, "error", err)
	}
}

// POST /api/v1/payments
func (h *PaymentHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())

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
	order, err := h.orders.findOwn(r.Context(), body.OrderID, userID)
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

	resp, err := h.payments.ProcessPayment(r.Context(), &pb.ProcessPaymentRequest{
		OrderId:  order.ID,
		UserId:   userID,
		Amount:   order.TotalAmount,
		Currency: order.Currency,
		Method:   pb.PaymentMethod(method),
	})
	if err != nil {
		writeGRPCError(w, r, err)
		return
	}

	switch p := resp.GetPayment(); p.GetStatus() {
	case pb.PaymentStatus_PAYMENT_COMPLETED:
		changed, err := h.orders.recordPayment(r.Context(), p.OrderId, p.Id)
		if errors.Is(err, errOrderClosed) {
			// The order was cancelled while it was being paid.
			h.giveBack(w, r, p)
			return
		}
		if err != nil {
			// The payment is safe: paying again finds it and repairs the link.
			slog.ErrorContext(r.Context(), "order not linked to its payment", "order_id", p.OrderId, "payment_id", p.Id, "error", err)
		}
		if changed || err != nil {
			h.notify(r.Context(), "payment.received", paymentEvent(r, p))
		}
	case pb.PaymentStatus_PAYMENT_FAILED:
		event := paymentEvent(r, p)
		event["reason"] = "Paiement refusé par l'opérateur"
		h.notify(r.Context(), "payment.failed", event)
	}

	writeSuccess(w, http.StatusOK, resp)
}

// giveBack refunds a payment whose order can no longer be served.
func (h *PaymentHandler) giveBack(w http.ResponseWriter, r *http.Request, p *pb.Payment) {
	_, err := h.payments.RefundPayment(context.WithoutCancel(r.Context()), &pb.RefundPaymentRequest{
		PaymentId: p.Id,
		Reason:    "Commande close pendant le paiement",
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "payment must be refunded by hand", "payment_id", p.Id, "error", err)
		writeError(w, http.StatusBadGateway, "order is closed and the refund failed, contact support")
		return
	}
	writeError(w, http.StatusConflict, "order is closed, payment refunded")
}

func paymentEvent(r *http.Request, p *pb.Payment) map[string]any {
	return map[string]any{
		"order_id":       p.OrderId,
		"payment_id":     p.Id,
		"user_id":        p.UserId,
		"customer_email": middleware.UserEmailFromContext(r.Context()),
		"customer_name":  middleware.UserNameFromContext(r.Context()),
		"amount":         p.Amount,
		"currency":       p.Currency,
		"payment_method": p.Method.String(),
		"transaction_id": p.TransactionRef,
		"status":         p.Status.String(),
	}
}

// GET /api/v1/payments/{id}
func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	payment, err := h.payments.GetPayment(r.Context(), &pb.GetPaymentRequest{
		Id: id,
	})
	if err != nil {
		writeGRPCError(w, r, err)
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

	resp, err := h.payments.ListPayments(r.Context(), &pb.ListPaymentsRequest{
		Page:   int32(page),
		Limit:  int32(limit),
		Status: status,
		UserId: owner,
	})
	if err != nil {
		writeGRPCError(w, r, err)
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
	// Le motif est facultatif : l'interface n'envoie aucun corps.
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	resp, err := h.payments.RefundPayment(r.Context(), &pb.RefundPaymentRequest{
		PaymentId: id,
		Reason:    body.Reason,
	})
	if err != nil {
		writeGRPCError(w, r, err)
		return
	}
	// L'argent est rendu ; un second appel réparerait le statut de la commande.
	if err := h.orders.recordRefund(r.Context(), resp.GetPayment().GetOrderId(), id); err != nil {
		slog.ErrorContext(r.Context(), "order not marked as refunded", "payment_id", id, "error", err)
	}

	writeSuccess(w, http.StatusOK, resp)
}
