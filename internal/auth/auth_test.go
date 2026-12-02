package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestToken(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "test-secret", 5*time.Minute)
	if err != nil {
		t.Fatalf("something is wrong: %v", err)
	}
	decoded, err := ValidateJWT(token, "test-secret")
	if err != nil {
		t.Fatalf("failed: %s", err)
	}
	if decoded != userID {
		t.Errorf("got %q, want %q", decoded, userID)
	}
}

func TestWrongSecret(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "test-secret", 5*time.Minute)
	if err != nil {
		t.Fatalf("something is wrong: %v", err)
	}
	decoded, err := ValidateJWT(token, "test-secret-wrong")
	if err == nil {
		t.Fatalf("expected an error got nil")
	}
	if decoded != uuid.Nil {
		t.Errorf("got %q, want %q", decoded, userID)
	}
}

func TestExpiredToken(t *testing.T) {
	userID := uuid.New()
	token, err := MakeJWT(userID, "test-secret", -5*time.Minute)
	if err != nil {
		t.Fatalf("something is wrong: %v", err)
	}
	_, err = ValidateJWT(token, "test-secret")
	if err == nil {
		t.Errorf("expected an error got nil")
	}
}

func TestGetBearerToken(t *testing.T) {
	token := "sufeof,fdsap,fgs.dfa.fdsadhsfodsah"
	header := make(http.Header, 0)
	header.Add("Authorization", "Bearer "+token)

	got, err := GetBearerToken(header)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != token {
		t.Errorf("got %q, want %q", got, token)
	}
}
