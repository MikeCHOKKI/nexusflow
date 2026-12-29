// ─── Payment Service ───────────────────────────────────────────
package payment

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/model"
)

var (
	ErrNotFound      = errors.New("payment not found")
	ErrNotRefundable = errors.New("only a completed payment can be refunded")
)

// providerTimeout bounds the provider call and the recording of its answer.
const providerTimeout = 10 * time.Second

// Provider moves the money (Wave, Orange Money, bank card...).
type Provider interface {
	// Charge returns a reference and whether the provider accepted the payment.
	// An error means that the outcome is unknown.
	Charge(ctx context.Context, p *model.Payment) (ref string, accepted bool, err error)
	Refund(ctx context.Context, p *model.Payment) error
}

// Filter selects payments. A zero value in a field means no filter.
type Filter struct {
	Page, Limit int
	Status      model.PaymentStatus
	UserID      string
}

// Totals sums up all the payments matching a filter, not only one page.
type Totals struct {
	Count  int
	Amount float64
}

// Store keeps the payments.
type Store interface {
	// Begin records p as processing. If the order already has a payment that is
	// in progress or completed, it returns that one instead, with created false.
	Begin(ctx context.Context, p *model.Payment) (current *model.Payment, created bool, err error)
	Finish(ctx context.Context, id string, status model.PaymentStatus, ref string) (*model.Payment, error)
	Get(ctx context.Context, id string) (*model.Payment, error)
	List(ctx context.Context, f Filter) ([]*model.Payment, Totals, error)
	// Refund holds the payment while giveBack runs, so that two simultaneous
	// refunds give the money back only once. Refunding again is not an error.
	Refund(ctx context.Context, id, reason string, giveBack func(*model.Payment) error) (*model.Payment, error)
}

// Service applies the payment rules on top of a store and a provider.
type Service struct {
	store    Store
	provider Provider
}

// NewService creates a payment service.
func NewService(store Store, provider Provider) *Service {
	return &Service{store: store, provider: provider}
}

// Pay charges an order once. A second attempt returns the first payment, so a
// caller that got no answer can safely try again. A refused payment can be retried.
func (s *Service) Pay(ctx context.Context, p model.Payment) (*model.Payment, error) {
	p.ID = uuid.NewString()
	current, created, err := s.store.Begin(ctx, &p)
	if err != nil || !created {
		return current, err
	}

	// From here on the money may have moved: record the outcome even if the
	// caller has given up.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), providerTimeout)
	defer cancel()

	ref, accepted, err := s.provider.Charge(ctx, current)
	if err != nil {
		// Unknown outcome: it stays "processing" rather than risking a second charge.
		return nil, err
	}
	status := model.Failed
	if accepted {
		status = model.Completed
	}
	return s.store.Finish(ctx, current.ID, status, ref)
}

// Get returns one payment.
func (s *Service) Get(ctx context.Context, id string) (*model.Payment, error) {
	return s.store.Get(ctx, id)
}

// List returns one page of payments, most recent first, and the totals.
func (s *Service) List(ctx context.Context, f Filter) ([]*model.Payment, Totals, error) {
	return s.store.List(ctx, f)
}

// Refund gives the money of a completed payment back.
func (s *Service) Refund(ctx context.Context, id, reason string) (*model.Payment, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), providerTimeout)
	defer cancel()
	return s.store.Refund(ctx, id, reason, func(p *model.Payment) error {
		return s.provider.Refund(ctx, p)
	})
}
