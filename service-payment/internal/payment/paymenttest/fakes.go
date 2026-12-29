// Package paymenttest replaces the database and the provider in tests.
package paymenttest

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/model"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment"
)

// Store keeps payments in memory, with the same rules as PostgreSQL.
type Store struct {
	mu       sync.Mutex
	payments []*model.Payment
}

func (s *Store) Begin(_ context.Context, p *model.Payment) (*model.Payment, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, other := range s.payments {
		if other.OrderID == p.OrderID && (other.Status == model.Processing || other.Status == model.Completed) {
			found := *other
			return &found, false, nil
		}
	}
	created := *p
	created.Status = model.Processing
	created.CreatedAt = time.Now()
	s.payments = append(s.payments, &created)
	result := created
	return &result, true, nil
}

func (s *Store) Finish(_ context.Context, id string, status model.PaymentStatus, ref string) (*model.Payment, error) {
	return s.update(id, func(p *model.Payment) error {
		p.Status, p.TransactionRef = status, ref
		return nil
	})
}

func (s *Store) Get(_ context.Context, id string) (*model.Payment, error) {
	return s.update(id, func(*model.Payment) error { return nil })
}

func (s *Store) List(_ context.Context, f payment.Filter) ([]*model.Payment, payment.Totals, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var found []*model.Payment
	for _, p := range s.payments {
		if (f.UserID == "" || p.UserID == f.UserID) && (f.Status == 0 || p.Status == f.Status) {
			found = append(found, p)
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].CreatedAt.After(found[j].CreatedAt) })
	totals := payment.Totals{Count: len(found)}
	for _, p := range found {
		totals.Amount += p.Amount
	}
	start := min((f.Page-1)*f.Limit, len(found))
	return found[start:min(start+f.Limit, len(found))], totals, nil
}

func (s *Store) Refund(_ context.Context, id, _ string, giveBack func(*model.Payment) error) (*model.Payment, error) {
	return s.update(id, func(p *model.Payment) error {
		if p.Status == model.Refunded {
			return nil
		}
		if p.Status != model.Completed {
			return payment.ErrNotRefundable
		}
		if err := giveBack(p); err != nil {
			return err
		}
		p.Status = model.Refunded
		return nil
	})
}

func (s *Store) update(id string, change func(*model.Payment) error) (*model.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.payments {
		if p.ID == id {
			if err := change(p); err != nil {
				return nil, err
			}
			result := *p
			return &result, nil
		}
	}
	return nil, payment.ErrNotFound
}

// Provider answers as told and counts its calls.
type Provider struct {
	mu               sync.Mutex
	Refuse           bool
	Err              error
	Charges, Refunds int
}

func (f *Provider) Charge(context.Context, *model.Payment) (string, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Charges++
	return "REF", !f.Refuse, f.Err
}

func (f *Provider) Refund(context.Context, *model.Payment) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Refunds++
	return f.Err
}
