package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
)

type fakeRepository struct {
	admins map[string]*AdminUser
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{admins: map[string]*AdminUser{}}
}

func (r *fakeRepository) DB() *gorm.DB {
	return nil
}

func (r *fakeRepository) WithTx(tx *gorm.DB) Repository {
	return r
}

func (r *fakeRepository) GetAdminByEmail(ctx context.Context, email string) (*AdminUser, error) {
	admin, ok := r.admins[normalizeEmail(email)]
	if !ok {
		return nil, ErrAdminNotFound
	}
	return admin, nil
}

func (r *fakeRepository) GetAdminByID(ctx context.Context, id string) (*AdminUser, error) {
	for _, admin := range r.admins {
		if admin.ID == id {
			return admin, nil
		}
	}
	return nil, ErrAdminNotFound
}

func (r *fakeRepository) CreateAdmin(ctx context.Context, admin *AdminUser) error {
	email := normalizeEmail(admin.Email)
	if _, ok := r.admins[email]; ok {
		return ErrDuplicateAdmin
	}
	if admin.ID == "" {
		admin.ID = "admin-1"
	}
	admin.Email = email
	r.admins[email] = admin
	return nil
}

func (r *fakeRepository) MarkLogin(ctx context.Context, id string, at time.Time) error {
	for _, admin := range r.admins {
		if admin.ID == id {
			admin.LastLoginAt = &at
			return nil
		}
	}
	return ErrAdminNotFound
}

func TestLoginReturnsTokenForActiveAdmin(t *testing.T) {
	repo := newFakeRepository()
	jwtManager, err := NewJWTManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}
	svc := NewService(repo, jwtManager)

	addTestAdmin(t, repo, "Owner@TrendMerch.Local", "correct-password", AdminStatusActive)

	resp, err := svc.Login(context.Background(), LoginRequest{
		Email:    "owner@trendmerch.local",
		Password: "correct-password",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected token")
	}
	if resp.Admin.Email != "owner@trendmerch.local" {
		t.Fatalf("expected normalized email, got %s", resp.Admin.Email)
	}

	claims, err := jwtManager.Parse(resp.Token)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.Role != AdminRoleOwner {
		t.Fatalf("expected owner role, got %s", claims.Role)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	repo := newFakeRepository()
	jwtManager, err := NewJWTManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}
	svc := NewService(repo, jwtManager)

	addTestAdmin(t, repo, "owner@trendmerch.local", "correct-password", AdminStatusActive)

	_, err = svc.Login(context.Background(), LoginRequest{
		Email:    "owner@trendmerch.local",
		Password: "wrong-password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func addTestAdmin(t *testing.T, repo *fakeRepository, email, password, status string) {
	t.Helper()

	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}
	if err := repo.CreateAdmin(context.Background(), &AdminUser{
		Name:         "Owner",
		Email:        email,
		PasswordHash: hash,
		Role:         AdminRoleOwner,
		Status:       status,
	}); err != nil {
		t.Fatalf("CreateAdmin() error = %v", err)
	}
}
