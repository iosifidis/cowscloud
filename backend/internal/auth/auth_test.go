package auth

import (
	"testing"
	"time"
)

func TestTokenSignAndVerify(t *testing.T) {
	tm := NewTokenManager("super-secret-test-key")
	u := User{ID: 42, Username: "maria", Role: "vet"}

	tok, err := tm.Sign(u, time.Hour)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}

	claims, err := tm.Verify(tok)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if claims.Sub != 42 || claims.Username != "maria" || claims.Role != "vet" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	// Tampered token must fail.
	if _, err := tm.Verify(tok + "x"); err == nil {
		t.Fatalf("expected error for tampered token")
	}

	// Expired token must fail.
	expired, err := tm.Sign(u, -time.Minute)
	if err != nil {
		t.Fatalf("Sign() expired error = %v", err)
	}
	if _, err := tm.Verify(expired); err == nil {
		t.Fatalf("expected error for expired token")
	}
}
