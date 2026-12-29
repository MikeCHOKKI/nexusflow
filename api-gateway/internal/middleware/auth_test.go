package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	pb "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
)

// fakeUsers remplace le service utilisateurs : un seul jeton est valable.
type fakeUsers struct{ pb.UserServiceClient }

func (fakeUsers) ValidateToken(_ context.Context, in *pb.ValidateTokenRequest, _ ...grpc.CallOption) (*pb.User, error) {
	if in.Token != "jeton-valable" {
		return nil, errors.New("jeton inconnu")
	}
	return &pb.User{Id: "u1", Role: "customer", Email: "alice@example.com", Name: "Alice"}, nil
}

func TestAuth(t *testing.T) {
	cases := []struct {
		name, header string
		wantCode     int
	}{
		{"sans en-tête", "", http.StatusUnauthorized},
		{"autre schéma", "Basic abcdef", http.StatusUnauthorized},
		{"jeton refusé", "Bearer inconnu", http.StatusUnauthorized},
		{"jeton valable", "Bearer jeton-valable", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var seen string
			next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				seen = UserIDFromContext(r.Context()) + "/" + UserRoleFromContext(r.Context())
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()

			Auth(&client.Clients{User: fakeUsers{}})(next).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("code %d, attendu %d", rec.Code, tc.wantCode)
			}
			if tc.wantCode == http.StatusOK {
				if seen != "u1/customer" {
					t.Errorf("identité transmise %q", seen)
				}
				return
			}
			if seen != "" {
				t.Error("la requête refusée a quand même atteint le service")
			}
			if !json.Valid(rec.Body.Bytes()) {
				t.Errorf("réponse d'erreur illisible : %s", rec.Body)
			}
		})
	}
}
