package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeUserStore struct {
	users map[string]*UserCredentials
}

func newFakeUserStore() *fakeUserStore {
	return &fakeUserStore{users: map[string]*UserCredentials{}}
}

func (s *fakeUserStore) FindCredentialsByEmail(ctx context.Context, email string) (*UserCredentials, error) {
	user, ok := s.users[normalizeEmail(email)]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (s *fakeUserStore) MarkLogin(ctx context.Context, userID string, at time.Time) error {
	for _, user := range s.users {
		if user.ID == userID {
			user.LastLoginAt = &at
			return nil
		}
	}
	return ErrUserNotFound
}

func TestLoginReturnsTokenForActiveUser(t *testing.T) {
	users := newFakeUserStore()
	jwtManager, err := NewJWTManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}
	svc := NewService(users, jwtManager)

	addTestUser(t, users, "Admin@TrendMerch.Local", "correct-password", "active")

	resp, err := svc.Login(context.Background(), LoginRequest{
		Email:    "admin@trendmerch.local",
		Password: "correct-password",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected token")
	}
	if resp.User.Email != "admin@trendmerch.local" {
		t.Fatalf("expected normalized email, got %s", resp.User.Email)
	}

	claims, err := jwtManager.Parse(resp.Token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.UserID != "user-1" {
		t.Fatalf("expected user ID, got %s", claims.UserID)
	}
	if claims.Role != "admin" {
		t.Fatalf("expected admin role, got %s", claims.Role)
	}
	if claims.Type != PrincipalTypeAdmin {
		t.Fatalf("expected admin type, got %s", claims.Type)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	users := newFakeUserStore()
	jwtManager, err := NewJWTManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}
	svc := NewService(users, jwtManager)

	addTestUser(t, users, "admin@trendmerch.local", "correct-password", "active")

	_, err = svc.Login(context.Background(), LoginRequest{
		Email:    "admin@trendmerch.local",
		Password: "wrong-password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func addTestUser(t *testing.T, users *fakeUserStore, email, password, status string) {
	t.Helper()

	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}
	normalizedEmail := normalizeEmail(email)
	users.users[normalizedEmail] = &UserCredentials{
		ID:              "user-1",
		Name:            "Admin",
		Email:           normalizedEmail,
		PasswordHash:    hash,
		Role:            "admin",
		Status:          status,
		CanAuthenticate: status == "active",
	}
}
