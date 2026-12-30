package telemetry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
)

// The same name is used in HTTP headers and in gRPC metadata.
const requestIDHeader = "x-request-id"

type requestIDKey struct{}

// WithRequestID attaches a request identifier to the context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID returns the identifier of the current request, or "".
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

func newRequestID() string {
	b := make([]byte, 8) // short enough to be read out to support
	rand.Read(b)
	return hex.EncodeToString(b)
}

// callFailed tells which service let us down.
func callFailed(ctx context.Context, to, operation, code string, err error) {
	slog.ErrorContext(ctx, "call failed", "to", to, "operation", operation, "code", code, "error", err)
}
