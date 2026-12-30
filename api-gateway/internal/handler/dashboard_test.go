package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	pb "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
	"google.golang.org/grpc"
)

type fakeUsers struct{ pb.UserServiceClient }

func (fakeUsers) ListUsers(context.Context, *pb.ListUsersRequest, ...grpc.CallOption) (*pb.ListUsersResponse, error) {
	return &pb.ListUsersResponse{Pagination: &pb.Pagination{Total: 3}}, nil
}

type fakeCatalog struct{ pb.CatalogServiceClient }

func (fakeCatalog) ListProducts(context.Context, *pb.ListProductsRequest, ...grpc.CallOption) (*pb.ListProductsResponse, error) {
	return &pb.ListProductsResponse{Pagination: &pb.Pagination{}}, nil
}

type fakeRevenue struct {
	pb.PaymentServiceClient
	err error
}

func (f fakeRevenue) ListPayments(_ context.Context, r *pb.ListPaymentsRequest, _ ...grpc.CallOption) (*pb.ListPaymentsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	if r.Status != pb.PaymentStatus_PAYMENT_COMPLETED {
		return nil, errors.New("only completed payments are revenue")
	}
	return &pb.ListPaymentsResponse{TotalAmount: 5000}, nil
}

func readStats(t *testing.T, payments fakeRevenue, orders http.HandlerFunc) map[string]any {
	t.Helper()
	srv := httptest.NewServer(orders)
	defer srv.Close()
	h := NewDashboardHandler(
		&client.Clients{User: fakeUsers{}, Catalog: fakeCatalog{}, Payment: payments},
		strings.TrimPrefix(srv.URL, "http://"),
	)
	rec := httptest.NewRecorder()
	h.Stats(rec, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/stats", nil))
	var body struct{ Data map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s, err %v", rec.Code, rec.Body, err)
	}
	return body.Data
}

func workingOrders(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/orders/stats" {
		w.Write([]byte(`{"success":true,"data":{"total":250,"by_day":[{"date":"2026-12-29","count":4}]}}`))
		return
	}
	w.Write([]byte(`{"success":true,"data":{"orders":[{"id":"o1","customer_name":"Alice","payment_id":null}]}}`))
}

func serviceStatus(t *testing.T, stats map[string]any, name string) string {
	t.Helper()
	for _, s := range stats["services"].([]any) {
		if service := s.(map[string]any); service["name"] == name {
			return service["status"].(string)
		}
	}
	t.Fatalf("%s is missing", name)
	return ""
}

func TestStatsRelayRealFigures(t *testing.T) {
	stats := readStats(t, fakeRevenue{}, workingOrders)

	want := map[string]float64{"totalUsers": 3, "totalProducts": 0, "totalOrders": 250, "totalRevenue": 5000}
	for key, value := range want {
		if stats[key] != value {
			t.Errorf("%s = %v, want %v", key, stats[key], value)
		}
	}
	order := stats["recentOrders"].([]any)[0].(map[string]any)
	if _, invented := order["paymentMethod"]; invented || order["customer_name"] != "Alice" {
		t.Errorf("recent order was altered: %v", order)
	}
	if got := serviceStatus(t, stats, "service-order"); got != "up" {
		t.Errorf("service-order is %s", got)
	}
}

func TestStatsNeverReplaceAMissingFigureByZero(t *testing.T) {
	stats := readStats(t, fakeRevenue{err: errors.New("down")}, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"success":false,"error":"base injoignable"}`, http.StatusInternalServerError)
	})

	for _, key := range []string{"totalRevenue", "totalOrders", "ordersTrend", "recentOrders"} {
		if value, present := stats[key]; !present || value != nil {
			t.Errorf("%s = %v, want null", key, value)
		}
	}
	for name, want := range map[string]string{"service-payment": "down", "service-order": "down", "service-user": "up"} {
		if got := serviceStatus(t, stats, name); got != want {
			t.Errorf("%s is %s, want %s", name, got, want)
		}
	}
}
