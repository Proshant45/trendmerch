package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
)

type fakeRepository struct {
	users map[string]*User
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{users: map[string]*User{}}
}

func (r *fakeRepository) DB() *gorm.DB {
	return nil
}

func (r *fakeRepository) WithTx(tx *gorm.DB) Repository {
	return r
}

func (r *fakeRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	user, ok := r.users[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (r *fakeRepository) FindByID(ctx context.Context, id string) (*User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *fakeRepository) Create(ctx context.Context, user *User) error {
	if user.ID == "" {
		user.ID = "user-1"
	}
	r.users[user.Email] = user
	return nil
}

func (r *fakeRepository) MarkLogin(ctx context.Context, id string, at time.Time) error {
	for _, user := range r.users {
		if user.ID == id {
			user.LastLoginAt = &at
			return nil
		}
	}
	return ErrUserNotFound
}

func TestMeReturnsActiveUser(t *testing.T) {
	repo := newFakeRepository()
	if err := repo.Create(context.Background(), &User{
		Name:   "Admin",
		Email:  "admin@trendmerch.local",
		Role:   UserRoleAdmin,
		Status: UserStatusActive,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	svc := NewService(repo)
	resp, err := svc.Me(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if resp.Email != "admin@trendmerch.local" {
		t.Fatalf("expected user email, got %s", resp.Email)
	}
}

func TestMeRejectsInactiveUser(t *testing.T) {
	repo := newFakeRepository()
	if err := repo.Create(context.Background(), &User{
		Name:   "Manager",
		Email:  "manager@trendmerch.local",
		Role:   UserRoleManager,
		Status: UserStatusInactive,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	svc := NewService(repo)
	_, err := svc.Me(context.Background(), "user-1")
	if !errors.Is(err, ErrUserInactive) {
		t.Fatalf("expected ErrUserInactive, got %v", err)
	}
}
