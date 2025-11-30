package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestValidToken(t *testing.T) {
	// arrange
	id := uuid.New()
	secret := "testsecret"
	expires := time.Minute

	// act
	token, err := MakeJWT(id, secret, expires)
	if err != nil {
		t.Fatalf("MakeJWT error: %v", err)
	}
	gotID, err := ValidateJWT(token, secret)

	// assert
	if err != nil {
		t.Fatalf("ValidateJWT error: %v", err)
	}
	if gotID != id {
		t.Fatalf("got %v, want %v", gotID, id)
	}
}

func TestExpiredToken(t *testing.T) {
	id := uuid.New()
	secret := "testsecret"
	expires := -time.Minute

	token, err := MakeJWT(id, secret, expires)
	if err != nil {
		t.Fatalf("MakeJWT error: %v", err)
	}
	if _, err := ValidateJWT(token, secret); err == nil {
		t.Fatalf("expectederror for expired token, got nil")
	}
}

func TestWrongSecret(t *testing.T) {
	id := uuid.New()
	token, err := MakeJWT(id, "secretA", time.Minute)
	if err != nil {
		t.Fatalf("MakeJWT error: %v", err)
	}
	if _, err := ValidateJWT(token, "secretB"); err == nil {
		t.Fatalf("expected error for wrong secret, got nil")
	}
}
