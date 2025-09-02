package auth

import "testing"

func TestPasswordHashing(t *testing.T) {
    password := "supersecret123"

    // Hash the password
    hash, err := HashPassword(password)
    if err != nil {
        t.Fatalf("failed to hash password: %v", err)
    }

    // Correct password should match
    if err := CheckPasswordHash(password, hash); err != nil {
        t.Errorf("expected password to match hash, got error: %v", err)
    }

    // Wrong password should NOT match
    if err := CheckPasswordHash("wrongpassword", hash); err == nil {
        t.Errorf("expected error for wrong password, got nil")
    }
}
