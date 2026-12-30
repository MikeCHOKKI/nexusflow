package telemetry

import (
	"context"
	"fmt"
	"log/slog"
	"path"
	"runtime/debug"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// UnaryClient sends the request identifier along with gRPC calls, and logs those
// that fail with the name of the service called.
func UnaryClient(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	if id := RequestID(ctx); id != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, requestIDHeader, id)
	}
	err := invoke(ctx, method, req, reply, cc, opts...)
	if code := status.Code(err); isFailure(code) {
		to := cc.Target()
		callFailed(ctx, to[strings.LastIndex(to, "/")+1:], path.Base(method), code.String(), err)
	}
	return err
}

// UnaryServer reads the request identifier, logs and measures the call, and
// turns a panic into an error, so that one request cannot stop the service.
func UnaryServer(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	if ids := metadata.ValueFromIncomingContext(ctx, requestIDHeader); len(ids) > 0 {
		ctx = WithRequestID(ctx, ids[0])
	}
	start := time.Now()
	defer func() {
		if p := recover(); p != nil {
			slog.ErrorContext(ctx, "panic", "error", fmt.Sprint(p), "stack", string(debug.Stack()))
			resp, err = nil, status.Error(codes.Internal, "internal error")
		}
		code := status.Code(err)
		record(ctx, start, path.Base(info.FullMethod), code.String(), isFailure(code))
	}()
	return handler(ctx, req)
}

// isFailure separates our failures from requests that were rightly refused.
func isFailure(code codes.Code) bool {
	switch code {
	case codes.Internal, codes.Unknown, codes.Unavailable, codes.DeadlineExceeded, codes.DataLoss, codes.Unimplemented:
		return true
	}
	return false
}
