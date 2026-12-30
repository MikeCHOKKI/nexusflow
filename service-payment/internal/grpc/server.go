// ─── gRPC Server Implementation ───────────────────────────────
package grpc

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	nexusflow "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"

	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/model"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment"
)

// PaymentServer implements the protobuf PaymentServiceServer interface.
type PaymentServer struct {
	nexusflow.UnimplementedPaymentServiceServer
	payments *payment.Service
}

// NewPaymentServer creates a PaymentServer backed by the given service.
func NewPaymentServer(payments *payment.Service) *PaymentServer {
	return &PaymentServer{payments: payments}
}

// ProcessPayment handles an incoming payment request.
func (s *PaymentServer) ProcessPayment(
	ctx context.Context,
	req *nexusflow.ProcessPaymentRequest,
) (*nexusflow.PaymentResponse, error) {
	// ── Validate input ──────────────────────────────────────────
	if req.OrderId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.Amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be positive")
	}
	if req.Currency == "" {
		return nil, status.Error(codes.InvalidArgument, "currency is required")
	}
	if req.Method == nexusflow.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "payment method is required")
	}

	// ── Process ─────────────────────────────────────────────────
	p, err := s.payments.Pay(ctx, model.Payment{
		OrderID:  req.OrderId,
		UserID:   req.UserId,
		Amount:   req.Amount,
		Currency: req.Currency,
		Method:   model.PaymentMethod(req.Method),
	})
	if err != nil {
		return nil, toStatus(ctx, "process payment", err)
	}

	// ── Response ────────────────────────────────────────────────
	msg := "Payment " + strings.ToLower(p.Status.Label())
	return &nexusflow.PaymentResponse{
		Payment: p.ToProto(),
		Message: msg,
	}, nil
}

// GetPayment retrieves a payment by ID.
func (s *PaymentServer) GetPayment(
	ctx context.Context,
	req *nexusflow.GetPaymentRequest,
) (*nexusflow.Payment, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "payment id is required")
	}

	p, err := s.payments.Get(ctx, req.Id)
	if err != nil {
		return nil, toStatus(ctx, "get payment", err)
	}

	return p.ToProto(), nil
}

// ListPayments returns a paginated list of payments.
func (s *PaymentServer) ListPayments(
	ctx context.Context,
	req *nexusflow.ListPaymentsRequest,
) (*nexusflow.ListPaymentsResponse, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	limit := int(req.GetLimit())
	if limit < 1 || limit > 100 {
		limit = 20
	}

	payments, totals, err := s.payments.List(ctx, payment.Filter{
		Page:   page,
		Limit:  limit,
		Status: model.PaymentStatus(req.GetStatus()),
		UserID: req.GetUserId(),
	})
	if err != nil {
		return nil, toStatus(ctx, "list payments", err)
	}

	protos := make([]*nexusflow.Payment, 0, len(payments))
	for _, p := range payments {
		protos = append(protos, p.ToProto())
	}

	totalPages := (totals.Count + limit - 1) / limit

	return &nexusflow.ListPaymentsResponse{
		Payments: protos,
		Pagination: &nexusflow.Pagination{
			Total:      int32(totals.Count),
			Page:       int32(page),
			Limit:      int32(limit),
			TotalPages: int32(totalPages),
		},
		TotalAmount: totals.Amount,
	}, nil
}

// RefundPayment processes a refund for an existing payment.
func (s *PaymentServer) RefundPayment(
	ctx context.Context,
	req *nexusflow.RefundPaymentRequest,
) (*nexusflow.PaymentResponse, error) {
	if req.PaymentId == "" {
		return nil, status.Error(codes.InvalidArgument, "payment_id is required")
	}

	p, err := s.payments.Refund(ctx, req.PaymentId, req.Reason)
	if err != nil {
		return nil, toStatus(ctx, "refund payment", err)
	}

	return &nexusflow.PaymentResponse{
		Payment: p.ToProto(),
		Message: "Payment refunded successfully",
	}, nil
}

// toStatus maps a domain error to a gRPC status. Unexpected errors are logged
// here and hidden from the caller.
func toStatus(ctx context.Context, action string, err error) error {
	switch {
	case errors.Is(err, payment.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, payment.ErrNotRefundable):
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	slog.ErrorContext(ctx, action+" failed", "error", err)
	return status.Error(codes.Internal, action+" failed")
}
