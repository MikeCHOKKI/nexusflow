package service

import (
	"context"
	"errors"
	"testing"

	"github.com/MikeCHOKKI/nexusflow/service-user/internal/db"
	"github.com/MikeCHOKKI/nexusflow/service-user/internal/model"
)

// fakeStore remplace PostgreSQL et Redis par un seul utilisateur en mémoire.
type fakeStore struct {
	user    *model.User
	revoked bool
	dbErr   error // panne de PostgreSQL
	redis   error // panne de Redis
}

func (f *fakeStore) CreateUser(_ context.Context, email, password, name string) (*model.User, error) {
	f.user = &model.User{ID: "u1", Email: email, Password: password, Name: name, Role: "customer", IsActive: true}
	return f.user, nil
}

func (f *fakeStore) GetUser(_ context.Context, id string) (*model.User, error) {
	if f.dbErr != nil {
		return nil, f.dbErr
	}
	if f.user == nil || f.user.ID != id {
		return nil, db.ErrNotFound
	}
	return f.user, nil
}

func (f *fakeStore) GetUserByEmail(_ context.Context, email string) (*model.User, error) {
	if f.dbErr != nil {
		return nil, f.dbErr
	}
	if f.user == nil || f.user.Email != email {
		return nil, db.ErrNotFound
	}
	return f.user, nil
}

func (f *fakeStore) IsTokenBlacklisted(context.Context, string) (bool, error) {
	return f.revoked, f.redis
}

func TestAccountLifecycle(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{}
	auth := NewAuthService(store, store, "secret-de-test")

	if _, _, _, err := auth.Register(ctx, "alice@example.com", "password123", "Alice"); err != nil {
		t.Fatal(err)
	}
	if store.user.Password == "password123" {
		t.Fatal("mot de passe conservé en clair")
	}
	if _, _, _, err := auth.Login(ctx, "alice@example.com", "password124"); err == nil {
		t.Error("mauvais mot de passe accepté")
	}
	token, _, _, err := auth.Login(ctx, "alice@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if user, err := auth.ValidateToken(ctx, token); err != nil || user.ID != "u1" {
		t.Fatalf("jeton refusé : %v (%v)", user, err)
	}

	t.Run("jeton signé avec un autre secret", func(t *testing.T) {
		if _, err := NewAuthService(store, store, "autre-secret").ValidateToken(ctx, token); err == nil {
			t.Error("jeton accepté")
		}
	})
	t.Run("jeton révoqué", func(t *testing.T) {
		store.revoked = true
		defer func() { store.revoked = false }()
		if _, err := auth.ValidateToken(ctx, token); err == nil {
			t.Error("jeton accepté")
		}
	})
	t.Run("Redis coupé : l'accès continue", func(t *testing.T) {
		store.redis = errors.New("connexion refusée")
		defer func() { store.redis = nil }()
		if _, err := auth.ValidateToken(ctx, token); err != nil {
			t.Errorf("jeton refusé : %v", err)
		}
	})
	t.Run("PostgreSQL coupé : une panne, pas un refus", func(t *testing.T) {
		store.dbErr = errors.New("connexion refusée")
		defer func() { store.dbErr = nil }()
		if _, err := auth.ValidateToken(ctx, token); !errors.Is(err, ErrUnavailable) {
			t.Errorf("jeton : erreur %v, attendu ErrUnavailable", err)
		}
		if _, _, _, err := auth.Login(ctx, "alice@example.com", "password123"); !errors.Is(err, ErrUnavailable) {
			t.Errorf("connexion : erreur %v, attendu ErrUnavailable", err)
		}
	})
	t.Run("compte désactivé", func(t *testing.T) {
		store.user.IsActive = false
		if _, err := auth.ValidateToken(ctx, token); err == nil {
			t.Error("jeton accepté")
		}
		if _, _, _, err := auth.Login(ctx, "alice@example.com", "password123"); err == nil {
			t.Error("connexion acceptée")
		}
	})
}
