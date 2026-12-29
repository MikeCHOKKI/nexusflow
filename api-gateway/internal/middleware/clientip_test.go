package middleware

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name, peer, realIP, want string
	}{
		{"appel direct, sans le port", "203.0.113.9:41000", "", "203.0.113.9"},
		{"appel direct avec en-tête falsifié", "203.0.113.9:41000", "1.2.3.4", "203.0.113.9"},
		{"à travers notre proxy", "172.20.0.5:41000", "198.51.100.7", "198.51.100.7"},
		{"proxy sans adresse valable", "172.20.0.5:41000", "n'importe quoi", "172.20.0.5"},
	}
	ips := NewClientIP("frontend")
	ips.lookup = func(context.Context, string) ([]string, error) { return []string{"172.20.0.5"}, nil }

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.peer
			r.Header.Set("X-Real-IP", tc.realIP)
			r.Header.Set("X-Forwarded-For", "9.9.9.9")
			if got := ips.Of(r); got != tc.want {
				t.Errorf("adresse %q, attendu %q", got, tc.want)
			}
		})
	}
}
