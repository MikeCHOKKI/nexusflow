package client

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
)

func TestEveryCallHasADeadline(t *testing.T) {
	err := withTimeout(context.Background(), "/service/methode", nil, nil, nil,
		func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) > callTimeout {
				t.Errorf("échéance %v (%v)", deadline, ok)
			}
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
}
