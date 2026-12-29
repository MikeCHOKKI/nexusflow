package service

import "testing"

func TestPasswordHash(t *testing.T) {
	hash, err := HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "password123" {
		t.Fatal("mot de passe conservé en clair")
	}
	if err := ComparePassword(hash, "password123"); err != nil {
		t.Errorf("bon mot de passe refusé : %v", err)
	}
	if ComparePassword(hash, "password124") == nil {
		t.Error("mauvais mot de passe accepté")
	}
}
