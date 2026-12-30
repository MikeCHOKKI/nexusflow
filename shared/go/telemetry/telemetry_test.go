package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// captureLogs returns a function that reads the last line written.
func captureLogs(t *testing.T) func() map[string]any {
	t.Helper()
	var out bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(newLogger(&out, "service-test"))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return func() map[string]any {
		t.Helper()
		lines := bytes.Split(bytes.TrimSpace(out.Bytes()), []byte("\n"))
		var entry map[string]any
		if err := json.Unmarshal(lines[len(lines)-1], &entry); err != nil {
			t.Fatalf("not JSON: %s", lines[len(lines)-1])
		}
		return entry
	}
}

func route(*http.Request) string { return "/orders/{id}" }

func TestObserveCreatesTheIdentifierAndPassesItOn(t *testing.T) {
	last := captureLogs(t)
	var received string
	service := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		received = r.Header.Get("X-Request-ID")
	}))
	defer service.Close()

	h := Observe(route)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, service.URL, nil)
		if _, err := (&http.Client{Transport: Transport{}}).Do(call); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	r := httptest.NewRequest(http.MethodGet, "/orders/42", nil)
	r.Header.Set("X-Request-ID", "chosen-by-the-caller")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)

	id := rec.Header().Get("X-Request-ID")
	if len(id) != 16 || received != id {
		t.Errorf("returned %q, sent to the service %q", id, received)
	}
	want := map[string]any{
		"level": "ERROR", "service": "service-test", "msg": "request", "request_id": id,
		"operation": "GET /orders/{id}", "path": "/orders/42", "code": "502",
	}
	entry := last()
	for key, value := range want {
		if entry[key] != value {
			t.Errorf("%s = %v, want %v", key, entry[key], value)
		}
	}
}

var info = &grpc.UnaryServerInfo{FullMethod: "/nexusflow.PaymentService/GetPayment"}

func TestIdentifierCrossesGRPC(t *testing.T) {
	last := captureLogs(t)
	invoke := func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
		sent, _ := metadata.FromOutgoingContext(ctx)
		_, err := UnaryServer(metadata.NewIncomingContext(context.Background(), sent), nil, info,
			func(ctx context.Context, _ any) (any, error) {
				if RequestID(ctx) != "abc" {
					t.Errorf("handler got %q", RequestID(ctx))
				}
				return nil, status.Error(codes.NotFound, "payment not found")
			})
		return err
	}
	_ = UnaryClient(WithRequestID(context.Background(), "abc"), "", nil, nil, nil, invoke)

	entry := last()
	if entry["request_id"] != "abc" || entry["code"] != "NotFound" || entry["operation"] != "GetPayment" {
		t.Errorf("logged %v", entry)
	}
	if entry["level"] != "INFO" {
		t.Errorf("a refused request is not a failure, got %v", entry["level"])
	}
}

func TestPanicBecomesAnError(t *testing.T) {
	last := captureLogs(t)
	_, err := UnaryServer(context.Background(), nil, info, func(context.Context, any) (any, error) {
		panic("boom")
	})
	if status.Code(err) != codes.Internal {
		t.Errorf("got %v, want an internal error", err)
	}
	if entry := last(); entry["level"] != "ERROR" || entry["code"] != "Internal" {
		t.Errorf("logged %v", entry)
	}
}

func TestFailedCallsNameTheServiceThatFailed(t *testing.T) {
	last := captureLogs(t)
	ctx := WithRequestID(context.Background(), "abc")

	conn, err := grpc.NewClient("passthrough:///service-catalog:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = UnaryClient(ctx, info.FullMethod, nil, nil, conn, func(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error {
		return status.Error(codes.Unavailable, "connection refused")
	})
	if entry := last(); entry["msg"] != "call failed" || entry["to"] != "service-catalog:50052" ||
		entry["operation"] != "GetPayment" || entry["request_id"] != "abc" {
		t.Errorf("gRPC failure logged as %v", entry)
	}

	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	address := broken.Listener.Addr().String()
	for _, want := range []string{"503", "Unreachable"} { // it answers an error, then stops
		r, _ := http.NewRequestWithContext(ctx, http.MethodPut, broken.URL+"/orders/42/payment", nil)
		_, _ = Transport{}.RoundTrip(r)
		if entry := last(); entry["msg"] != "call failed" || entry["to"] != address || entry["code"] != want {
			t.Errorf("HTTP failure logged as %v, want code %s", entry, want)
		}
		broken.Close()
	}
}
