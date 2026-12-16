package token_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

var testKey = []byte("test-signing-key-that-is-long-enough-for-hmac")

func TestGenerateAndValidateAccessToken_RoundTrip(t *testing.T) {
	t.Parallel()
	id := uuid.New()
	role := "user"

	signed, err := GenerateAccessToken(id, role, testKey, time.Hour)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	claims, err := ValidateAccessToken(signed, testKey)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if claims.UserID != id {
		t.Fatalf("userID mismatch: want %v got %v", id, claims.UserID)
	}
	if claims.Role != role {
		t.Fatalf("role mismatch: want %v got %v", role, claims.Role)
	}
}

func TestValidateAccessToken_ExpiredToken(t *testing.T) {
	t.Parallel()
	signed, err := GenerateAccessToken(uuid.New(), "user", testKey, -time.Second)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err = ValidateAccessToken(signed, testKey); err == nil {
		t.Fatal("expected error for expired token")
	}
}

func TestValidateAccessToken_WrongKey(t *testing.T) {
	t.Parallel()
	signed, err := GenerateAccessToken(uuid.New(), "user", testKey, time.Hour)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err = ValidateAccessToken(signed, []byte("wrong-key-that-is-also-long-enough")); err == nil {
		t.Fatal("expected error for wrong signing key")
	}
}

func TestValidateAccessToken_InvalidString(t *testing.T) {
	t.Parallel()
	if _, err := ValidateAccessToken("not.a.jwt", testKey); err == nil {
		t.Fatal("expected error for invalid token string")
	}
}

func TestGenerateRefreshToken_UniqueNonEmpty(t *testing.T) {
	t.Parallel()
	a := GenerateRefreshToken()
	b := GenerateRefreshToken()
	if a == "" {
		t.Fatal("expected non-empty refresh token")
	}
	if a == b {
		t.Fatal("expected unique tokens")
	}
}
