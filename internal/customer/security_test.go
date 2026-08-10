package customer

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestNormalizeEmailAndPasswordRules(t *testing.T) {
	email, err := NormalizeEmail(" Customer@Example.COM ")
	if err != nil || email != "customer@example.com" {
		t.Fatalf("NormalizeEmail() = %q, %v", email, err)
	}
	if _, err := NormalizeEmail("not-an-email"); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("expected invalid email, got %v", err)
	}
	if err := ValidatePassword(" 123456 "); err != nil {
		t.Fatalf("spaces are password bytes and must not be trimmed: %v", err)
	}
	if err := ValidatePassword("1234567"); !errors.Is(err, ErrPasswordInvalid) {
		t.Fatalf("expected short password rejection, got %v", err)
	}
	if err := ValidatePassword(strings.Repeat("x", 73)); !errors.Is(err, ErrPasswordInvalid) {
		t.Fatalf("expected bcrypt length rejection, got %v", err)
	}
}

func TestOTPDigestIsPurposeAndDestinationBound(t *testing.T) {
	pepper := []byte("separate-test-pepper")
	digest := digestSecret(pepper, "registration", "customer@example.com", "123456")
	if bytes.Equal(digest, []byte("123456")) {
		t.Fatal("digest persisted plaintext")
	}
	if bytes.Equal(digest, digestSecret(pepper, "password_reset", "customer@example.com", "123456")) {
		t.Fatal("digest must be purpose-bound")
	}
	if bytes.Equal(digest, digestSecret(pepper, "registration", "other@example.com", "123456")) {
		t.Fatal("digest must be destination-bound")
	}
}
