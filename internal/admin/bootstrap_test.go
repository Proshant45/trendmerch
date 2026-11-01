package admin

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBootstrapAdminCreatesActiveAdminWithSuppliedCredentials(t *testing.T) {
	repo := newFakeRepository()
	if err := BootstrapAdmin(context.Background(), repo, " Owner ", " OWNER@example.com ", " A-unique-owner-password "); err != nil {
		t.Fatal(err)
	}
	user, err := repo.FindByEmail(context.Background(), "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "Owner" || user.Role != UserRoleAdmin || user.Status != UserStatusActive {
		t.Fatalf("unexpected administrator: %#v", user)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("A-unique-owner-password")); err != nil {
		t.Fatal("supplied password was not hashed correctly")
	}
	if _, err := repo.FindByEmail(context.Background(), "admin@example.com"); !errors.Is(err, ErrUserNotFound) {
		t.Fatal("bootstrap must not create the default development account")
	}
}

func TestBootstrapAdminDoesNotOverwriteOrPromoteExistingUser(t *testing.T) {
	repo := newFakeRepository()
	existing := createTestUser(t, repo, "Manager", "owner@example.com", UserRoleManager, UserStatusInactive, "Existing-password")
	originalHash := existing.PasswordHash
	err := BootstrapAdmin(context.Background(), repo, "Owner", "owner@example.com", "Replacement-password")
	if !errors.Is(err, ErrDuplicateUser) {
		t.Fatalf("expected existing-account error, got %v", err)
	}
	user, _ := repo.FindByEmail(context.Background(), "owner@example.com")
	if user.Name != "Manager" || user.Role != UserRoleManager || user.Status != UserStatusInactive || user.PasswordHash != originalHash {
		t.Fatal("bootstrap modified an existing account")
	}
}

func TestBootstrapAdminRejectsInvalidCredentials(t *testing.T) {
	for _, tc := range []struct{ name, email, password string }{
		{"", "owner@example.com", "Valid-password"},
		{"Owner", "invalid-email", "Valid-password"},
		{"Owner", "Owner <owner@example.com>", "Valid-password"},
		{"Owner", "owner@example.com", "short"},
	} {
		t.Run(tc.name+tc.email+tc.password, func(t *testing.T) {
			if err := BootstrapAdmin(context.Background(), newFakeRepository(), tc.name, tc.email, tc.password); err == nil {
				t.Fatal("expected invalid credentials to be rejected")
			}
		})
	}
}
