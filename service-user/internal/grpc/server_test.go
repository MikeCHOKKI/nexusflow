package grpc

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	nexusflow "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
)

// Les demandes incomplètes sont refusées avant tout accès à la base (nil ici).
func TestRegisterRejectsInvalidInput(t *testing.T) {
	srv := NewUserServer(nil, nil)
	cases := map[string]*nexusflow.RegisterRequest{
		"sans e-mail":             {Password: "motdepasse", Name: "Alice"},
		"sans mot de passe":       {Email: "a@example.com", Name: "Alice"},
		"sans nom":                {Email: "a@example.com", Password: "motdepasse"},
		"mot de passe trop court": {Email: "a@example.com", Password: "court", Name: "Alice"},
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := srv.Register(context.Background(), req); status.Code(err) != codes.InvalidArgument {
				t.Errorf("erreur %v, attendu InvalidArgument", err)
			}
		})
	}
}
