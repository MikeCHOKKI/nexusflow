package payment_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/model"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment/paymenttest"
)

var order = model.Payment{OrderID: "c1", UserID: "alice", Amount: 5000, Currency: "XOF", Method: model.Wave}

func TestOrderIsChargedOnce(t *testing.T) {
	provider := &paymenttest.Provider{}
	svc := payment.NewService(&paymenttest.Store{}, provider)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Pay(context.Background(), order); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if provider.Charges != 1 {
		t.Errorf("%d débits, attendu 1", provider.Charges)
	}
}

func TestRefusedPaymentCanBeRetried(t *testing.T) {
	provider := &paymenttest.Provider{Refuse: true}
	svc := payment.NewService(&paymenttest.Store{}, provider)

	first, err := svc.Pay(context.Background(), order)
	if err != nil || first.Status != model.Failed {
		t.Fatalf("paiement %v (%v), attendu refusé", first, err)
	}
	provider.Refuse = false
	second, err := svc.Pay(context.Background(), order)
	if err != nil || second.Status != model.Completed || second.ID == first.ID {
		t.Errorf("second essai %v (%v), attendu un nouveau paiement accepté", second, err)
	}
}

func TestUnknownOutcomeIsNotChargedAgain(t *testing.T) {
	provider := &paymenttest.Provider{Err: errors.New("prestataire muet")}
	svc := payment.NewService(&paymenttest.Store{}, provider)

	if _, err := svc.Pay(context.Background(), order); err == nil {
		t.Fatal("erreur du prestataire masquée")
	}
	again, err := svc.Pay(context.Background(), order)
	if err != nil || again.Status != model.Processing || provider.Charges != 1 {
		t.Errorf("second essai %v (%v), %d débits", again, err, provider.Charges)
	}
}

func TestRefund(t *testing.T) {
	ctx := context.Background()
	provider := &paymenttest.Provider{}
	svc := payment.NewService(&paymenttest.Store{}, provider)
	paid, err := svc.Pay(ctx, order)
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		got, err := svc.Refund(ctx, paid.ID, "")
		if err != nil || got.Status != model.Refunded {
			t.Fatalf("remboursement %d : %v (%v)", i+1, got, err)
		}
	}
	if provider.Refunds != 1 {
		t.Errorf("argent rendu %d fois", provider.Refunds)
	}
	if _, err := svc.Refund(ctx, "inconnu", ""); !errors.Is(err, payment.ErrNotFound) {
		t.Errorf("erreur %v, attendu ErrNotFound", err)
	}

	// Un remboursement bloquait tous les paiements suivants.
	other := order
	other.OrderID = "c2"
	if _, err := svc.Pay(ctx, other); err != nil {
		t.Errorf("paiement suivant : %v", err)
	}
}

func TestRefusedPaymentIsNotRefundable(t *testing.T) {
	svc := payment.NewService(&paymenttest.Store{}, &paymenttest.Provider{Refuse: true})
	p, _ := svc.Pay(context.Background(), order)
	if _, err := svc.Refund(context.Background(), p.ID, ""); !errors.Is(err, payment.ErrNotRefundable) {
		t.Errorf("erreur %v, attendu ErrNotRefundable", err)
	}
}
