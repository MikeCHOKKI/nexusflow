package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	pb "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fakePayments remplace le service de paiement.
type fakePayments struct {
	pb.PaymentServiceClient
	status   pb.PaymentStatus
	err      error
	refunded []string
}

func (f *fakePayments) ProcessPayment(_ context.Context, r *pb.ProcessPaymentRequest, _ ...grpc.CallOption) (*pb.PaymentResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &pb.PaymentResponse{Payment: &pb.Payment{Id: "p1", OrderId: r.OrderId, Amount: r.Amount, Status: f.status}}, nil
}

func (f *fakePayments) RefundPayment(_ context.Context, r *pb.RefundPaymentRequest, _ ...grpc.CallOption) (*pb.PaymentResponse, error) {
	f.refunded = append(f.refunded, r.PaymentId)
	return &pb.PaymentResponse{Payment: &pb.Payment{Id: r.PaymentId}}, nil
}

func TestProcessPayment(t *testing.T) {
	cases := []struct {
		name       string
		status     pb.PaymentStatus
		err        error
		linkCode   int
		linkBody   string
		wantCode   int
		wantLinked bool
		wantEvents []string
		wantRefund bool
	}{
		{name: "accepté", status: pb.PaymentStatus_PAYMENT_COMPLETED, linkCode: 200, linkBody: `{"data":{"changed":true}}`,
			wantCode: 200, wantLinked: true, wantEvents: []string{"payment.received"}},
		{name: "déjà payé : pas de second reçu", status: pb.PaymentStatus_PAYMENT_COMPLETED, linkCode: 200, linkBody: `{"data":{"changed":false}}`,
			wantCode: 200, wantLinked: true},
		{name: "refusé : pas de reçu", status: pb.PaymentStatus_PAYMENT_FAILED,
			wantCode: 200, wantEvents: []string{"payment.failed"}},
		{name: "commande annulée entre-temps : remboursé", status: pb.PaymentStatus_PAYMENT_COMPLETED, linkCode: 409, linkBody: `{}`,
			wantCode: 409, wantLinked: true, wantRefund: true},
		{name: "commandes en panne : le paiement reste valable", status: pb.PaymentStatus_PAYMENT_COMPLETED, linkCode: 500, linkBody: `{}`,
			wantCode: 200, wantLinked: true, wantEvents: []string{"payment.received"}},
		{name: "service de paiement muet", err: status.Error(codes.DeadlineExceeded, "trop long"), wantCode: 503},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			linked := false
			orders := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					w.Write([]byte(`{"data":{"id":"c1","total_amount":5000,"currency":"XOF","status":"pending"}}`))
					return
				}
				linked = r.URL.Path == "/orders/c1/payment"
				w.WriteHeader(tc.linkCode)
				w.Write([]byte(tc.linkBody))
			}))
			defer orders.Close()

			payments := &fakePayments{status: tc.status, err: tc.err}
			var events []string
			h := &PaymentHandler{
				payments: payments,
				orders:   NewOrderHandler(strings.TrimPrefix(orders.URL, "http://")),
				notify:   func(_ context.Context, event string, _ map[string]any) { events = append(events, event) },
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/payments", strings.NewReader(`{"order_id":"c1","method":"WAVE"}`))
			rec := httptest.NewRecorder()
			h.ProcessPayment(rec, asUser(req, "alice", "alice@example.com"))

			if rec.Code != tc.wantCode {
				t.Errorf("code %d, attendu %d : %s", rec.Code, tc.wantCode, rec.Body)
			}
			if linked != tc.wantLinked {
				t.Errorf("commande prévenue : %v, attendu %v", linked, tc.wantLinked)
			}
			if !slices.Equal(events, tc.wantEvents) {
				t.Errorf("notifications %v, attendu %v", events, tc.wantEvents)
			}
			if (len(payments.refunded) == 1) != tc.wantRefund {
				t.Errorf("remboursements %v", payments.refunded)
			}
		})
	}
}
