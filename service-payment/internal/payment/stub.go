package payment

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/model"
)

// StubProvider simulates a payment provider: it answers in 50 to 200 ms and
// refuses one payment out of ten. No money moves.
type StubProvider struct{}

// Charge implements Provider.
func (StubProvider) Charge(ctx context.Context, _ *model.Payment) (string, bool, error) {
	if err := simulateDelay(ctx); err != nil {
		return "", false, err
	}
	ref := fmt.Sprintf("PROV-%d-%06d", time.Now().UnixNano(), rand.Intn(1_000_000))
	return ref, rand.Float64() < 0.9, nil
}

// Refund implements Provider.
func (StubProvider) Refund(ctx context.Context, _ *model.Payment) error {
	return simulateDelay(ctx)
}

func simulateDelay(ctx context.Context) error {
	select {
	case <-time.After(time.Duration(50+rand.Intn(150)) * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
