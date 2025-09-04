package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T) {
	
	userID := uuid.New()
	secret := "supersecret"
	expires := time.Minute * 5

	tokenString, err := MakeJWT(userID, secret, expires)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}
	if tokenString == "" {
		t.Fatal("MakeJWT returned empty token")
	}

	returnedID, err := ValidateJWT(tokenString, secret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}

	if returnedID != userID {
		t.Errorf("expected %s, got %s", userID, returnedID)
	}

	// Test invalid secret
	_, err = ValidateJWT(tokenString, "wrongsecret")
	if err == nil {
		t.Error("expected error with wrong secret, got nil")
	}

	// Test expired token
	shortToken, err := MakeJWT(userID, secret, -time.Minute)
	if err != nil {
		t.Fatalf("MakeJWT failed for expired token: %v", err)
	}
	_, err = ValidateJWT(shortToken, secret)
	if err == nil {
		t.Error("expected error for expired token, got nil")
	}
}
