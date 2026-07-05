package admin

import (
	"context"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestSeedDefaultUsersCreatesMissingUsers(t *testing.T) {
	repo := newFakeRepository()

	if err := SeedDefaultUsers(context.Background(), repo); err != nil {
		t.Fatalf("SeedDefaultUsers() error = %v", err)
	}

	adminUser, err := repo.FindByEmail(context.Background(), "admin@example.com")
	if err != nil {
		t.Fatalf("expected seeded admin user: %v", err)
	}
	if adminUser.Name != "Admin User" || adminUser.Role != UserRoleAdmin || adminUser.Status != UserStatusActive {
		t.Fatalf("unexpected admin seed: %#v", adminUser)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(adminUser.PasswordHash), []byte("SecurePass123")); err != nil {
		t.Fatalf("expected seeded admin password to match: %v", err)
	}

	managerUser, err := repo.FindByEmail(context.Background(), "manager@example.com")
	if err != nil {
		t.Fatalf("expected seeded manager user: %v", err)
	}
	if managerUser.Name != "Manager User" || managerUser.Role != UserRoleManager || managerUser.Status != UserStatusActive {
		t.Fatalf("unexpected manager seed: %#v", managerUser)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(managerUser.PasswordHash), []byte("SecurePass123")); err != nil {
		t.Fatalf("expected seeded manager password to match: %v", err)
	}
}

func TestSeedDefaultUsersLeavesExistingUsersUnchanged(t *testing.T) {
	repo := newFakeRepository()
	existing := createTestUser(t, repo, "Existing Admin", "ADMIN@example.com", UserRoleAdmin, UserStatusInactive, "ExistingPass123")
	originalHash := existing.PasswordHash

	if err := SeedDefaultUsers(context.Background(), repo); err != nil {
		t.Fatalf("SeedDefaultUsers() error = %v", err)
	}

	adminUser, err := repo.FindByEmail(context.Background(), "admin@example.com")
	if err != nil {
		t.Fatalf("expected existing admin user: %v", err)
	}
	if adminUser.Name != "Existing Admin" {
		t.Fatalf("expected existing name to be unchanged, got %s", adminUser.Name)
	}
	if adminUser.Status != UserStatusInactive {
		t.Fatalf("expected existing status to be unchanged, got %s", adminUser.Status)
	}
	if adminUser.PasswordHash != originalHash {
		t.Fatal("expected existing password hash to be unchanged")
	}

	if _, err := repo.FindByEmail(context.Background(), "manager@example.com"); err != nil {
		t.Fatalf("expected missing manager to be created: %v", err)
	}
}
