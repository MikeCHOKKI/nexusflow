package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/middleware"
)

func asUser(r *http.Request, id, email string) *http.Request {
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, id)
	return r.WithContext(context.WithValue(ctx, middleware.UserEmailKey, email))
}

// Un client ne doit pas pouvoir commander au nom d'un autre.
func TestCreateOrderUsesAuthenticatedIdentity(t *testing.T) {
	var received map[string]any
	orders := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":"commande-1"}}`))
	}))
	defer orders.Close()

	body := `{"user_id":"victime","customer_email":"victime@example.com",
		"items":[{"product_id":"p1","quantity":2,"unit_price":1,"product_name":"Faux nom"}]}`
	req := asUser(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)), "alice", "alice@example.com")
	rec := httptest.NewRecorder()
	NewOrderHandler(strings.TrimPrefix(orders.URL, "http://")).CreateOrder(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("code %d : %s", rec.Code, rec.Body)
	}
	if received["user_id"] != "alice" || received["customer_email"] != "alice@example.com" {
		t.Errorf("identité envoyée au service : %v", received)
	}
	item := received["items"].([]any)[0].(map[string]any)
	if len(item) != 2 || item["product_id"] != "p1" || item["quantity"] != 2.0 {
		t.Errorf("article transmis %v : seuls le produit et la quantité devraient passer", item)
	}
	var out struct {
		Data struct{ ID string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Data.ID != "commande-1" {
		t.Errorf("réponse %s (%v)", rec.Body, err)
	}
}

func TestCreateOrderReportsServiceRefusal(t *testing.T) {
	orders := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"success":false,"error":"panier vide"}`))
	}))
	defer orders.Close()

	req := asUser(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{}`)), "alice", "")
	rec := httptest.NewRecorder()
	NewOrderHandler(strings.TrimPrefix(orders.URL, "http://")).CreateOrder(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("code %d, attendu 400", rec.Code)
	}
}
