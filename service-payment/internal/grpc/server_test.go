package grpc

import (
	"context"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	nexusflow "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment/paymenttest"
)

func newService() *payment.Service {
	return payment.NewService(&paymenttest.Store{}, &paymenttest.Provider{})
}

func validRequest() *nexusflow.ProcessPaymentRequest {
	return &nexusflow.ProcessPaymentRequest{
		OrderId: "commande-1", UserId: "alice", Amount: 5000, Currency: "XOF",
		Method: nexusflow.PaymentMethod_WAVE,
	}
}

func TestProcessPaymentRejectsInvalidInput(t *testing.T) {
	srv := NewPaymentServer(newService())
	cases := map[string]func(*nexusflow.ProcessPaymentRequest){
		"sans commande":          func(r *nexusflow.ProcessPaymentRequest) { r.OrderId = "" },
		"sans client":            func(r *nexusflow.ProcessPaymentRequest) { r.UserId = "" },
		"montant nul":            func(r *nexusflow.ProcessPaymentRequest) { r.Amount = 0 },
		"montant négatif":        func(r *nexusflow.ProcessPaymentRequest) { r.Amount = -1 },
		"sans devise":            func(r *nexusflow.ProcessPaymentRequest) { r.Currency = "" },
		"sans moyen de paiement": func(r *nexusflow.ProcessPaymentRequest) { r.Method = 0 },
	}
	for name, spoil := range cases {
		t.Run(name, func(t *testing.T) {
			req := validRequest()
			spoil(req)
			if _, err := srv.ProcessPayment(context.Background(), req); status.Code(err) != codes.InvalidArgument {
				t.Errorf("erreur %v, attendu InvalidArgument", err)
			}
		})
	}
}

func TestPaymentCanBeReadBackAndListed(t *testing.T) {
	ctx := context.Background()
	srv := NewPaymentServer(newService())

	var last *nexusflow.Payment
	for i := 0; i < 3; i++ {
		req := validRequest()
		req.OrderId = fmt.Sprintf("commande-%d", i)
		resp, err := srv.ProcessPayment(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		last = resp.Payment
	}

	got, err := srv.GetPayment(ctx, &nexusflow.GetPaymentRequest{Id: last.Id})
	if err != nil || got.Amount != 5000 || got.TransactionRef != last.TransactionRef {
		t.Errorf("paiement relu : %v (%v)", got, err)
	}

	page, err := srv.ListPayments(ctx, &nexusflow.ListPaymentsRequest{Page: 1, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Payments) != 2 || page.Pagination.Total != 3 || page.Pagination.TotalPages != 2 {
		t.Errorf("page de %d paiements, pagination %v", len(page.Payments), page.Pagination)
	}
	if page.TotalAmount != 15000 {
		t.Errorf("montant total %v, attendu celui des 3 paiements", page.TotalAmount)
	}
	if page.Payments[0].Id != last.Id {
		t.Error("le paiement le plus récent devrait être en premier")
	}
}

func TestGetUnknownPayment(t *testing.T) {
	srv := NewPaymentServer(newService())
	_, err := srv.GetPayment(context.Background(), &nexusflow.GetPaymentRequest{Id: "inconnu"})
	if status.Code(err) != codes.NotFound {
		t.Errorf("erreur %v, attendu NotFound", err)
	}
}

func TestListPaymentsOfOneUser(t *testing.T) {
	ctx := context.Background()
	srv := NewPaymentServer(newService())
	for _, user := range []string{"alice", "bob"} {
		req := validRequest()
		req.UserId, req.OrderId = user, "commande-"+user
		if _, err := srv.ProcessPayment(ctx, req); err != nil {
			t.Fatal(err)
		}
	}

	page, err := srv.ListPayments(ctx, &nexusflow.ListPaymentsRequest{UserId: "bob"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Payments) != 1 || page.Payments[0].UserId != "bob" || page.Pagination.Total != 1 {
		t.Errorf("paiements de bob : %v", page)
	}
}

func TestRefundErrors(t *testing.T) {
	ctx := context.Background()
	srv := NewPaymentServer(payment.NewService(&paymenttest.Store{}, &paymenttest.Provider{Refuse: true}))
	refused, err := srv.ProcessPayment(ctx, validRequest())
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]codes.Code{
		"":                 codes.InvalidArgument,
		"inconnu":          codes.NotFound,
		refused.Payment.Id: codes.FailedPrecondition,
	} {
		_, err := srv.RefundPayment(ctx, &nexusflow.RefundPaymentRequest{PaymentId: id})
		if status.Code(err) != want {
			t.Errorf("remboursement de %q : %v, attendu %v", id, err, want)
		}
	}
}
