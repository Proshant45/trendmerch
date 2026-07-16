package admin

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type fakeRepository struct {
	users       map[string]*User
	permissions map[string][]string
	nextID      int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{users: map[string]*User{}, permissions: map[string][]string{}, nextID: 1}
}

func (r *fakeRepository) DB() *gorm.DB {
	return nil
}

func (r *fakeRepository) WithTx(tx *gorm.DB) Repository {
	return r
}

func (r *fakeRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	user, ok := r.users[normalizeEmail(email)]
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

func (r *fakeRepository) ListPermissions(_ context.Context, userID string) ([]string, error) {
	return append([]string(nil), r.permissions[userID]...), nil
}

func (r *fakeRepository) Create(ctx context.Context, user *User) error {
	user.Email = normalizeEmail(user.Email)
	if _, exists := r.users[user.Email]; exists {
		return ErrDuplicateUser
	}
	if user.ID == "" {
		user.ID = fmt.Sprintf("user-%d", r.nextID)
		r.nextID++
	}
	if user.Status == "" {
		user.Status = UserStatusActive
	}
	r.users[user.Email] = user
	return nil
}

func (r *fakeRepository) List(ctx context.Context, filter UserFilter) ([]User, error) {
	var users []User
	for _, user := range r.users {
		if filter.Role != "" && user.Role != filter.Role {
			continue
		}
		if filter.Status != "" && user.Status != filter.Status {
			continue
		}
		users = append(users, *user)
	}
	return users, nil
}

func (r *fakeRepository) Update(ctx context.Context, user *User) error {
	var currentEmail string
	for email, existing := range r.users {
		if existing.ID == user.ID {
			currentEmail = email
			break
		}
	}
	if currentEmail == "" {
		return ErrUserNotFound
	}

	user.Email = normalizeEmail(user.Email)
	if existing, exists := r.users[user.Email]; exists && existing.ID != user.ID {
		return ErrDuplicateUser
	}

	delete(r.users, currentEmail)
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
	repo.permissions["user-1"] = []string{PermissionDropsManage, PermissionDropsActivate}
	resp, err := svc.Me(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if resp.Email != "admin@trendmerch.local" {
		t.Fatalf("expected user email, got %s", resp.Email)
	}
	if len(resp.Permissions) != 2 || resp.Permissions[0] != PermissionDropsManage || resp.Permissions[1] != PermissionDropsActivate {
		t.Fatalf("expected effective permissions, got %#v", resp.Permissions)
	}
}

func TestCreateUserRequiresAdminActor(t *testing.T) {
	repo := newFakeRepository()
	manager := createTestUser(t, repo, "Manager", "manager@trendmerch.local", UserRoleManager, UserStatusActive, "irrelevant")

	svc := NewService(repo)
	_, err := svc.CreateUser(context.Background(), Actor{UserID: manager.ID, Role: UserRoleManager}, CreateUserRequest{
		Name:     "New Admin",
		Email:    "new-admin@example.com",
		Password: "SecurePass123",
		Role:     UserRoleAdmin,
	})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestCreateUserNormalizesEmailHashesPasswordAndDefaultsActiveStatus(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")

	svc := NewService(repo)
	resp, err := svc.CreateUser(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, CreateUserRequest{
		Name:     " Manager User ",
		Email:    " MANAGER@EXAMPLE.COM ",
		Password: "SecurePass123",
		Role:     " manager ",
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if resp.Email != "manager@example.com" {
		t.Fatalf("expected normalized email, got %s", resp.Email)
	}
	if resp.Status != UserStatusActive {
		t.Fatalf("expected active status, got %s", resp.Status)
	}

	stored, err := repo.FindByEmail(context.Background(), "manager@example.com")
	if err != nil {
		t.Fatalf("FindByEmail() error = %v", err)
	}
	if stored.PasswordHash == "SecurePass123" {
		t.Fatal("expected password to be hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("SecurePass123")); err != nil {
		t.Fatalf("expected password hash to match: %v", err)
	}
}

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	createTestUser(t, repo, "Existing", "existing@example.com", UserRoleManager, UserStatusInactive, "irrelevant")

	svc := NewService(repo)
	_, err := svc.CreateUser(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, CreateUserRequest{
		Name:     "Existing Again",
		Email:    "EXISTING@example.com",
		Password: "SecurePass123",
		Role:     UserRoleManager,
	})
	if !errors.Is(err, ErrDuplicateUser) {
		t.Fatalf("expected ErrDuplicateUser, got %v", err)
	}
}

func TestListUsersIncludesInactiveUsersAndFiltersByStatus(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	createTestUser(t, repo, "Active Manager", "active-manager@example.com", UserRoleManager, UserStatusActive, "irrelevant")
	createTestUser(t, repo, "Inactive Manager", "inactive-manager@example.com", UserRoleManager, UserStatusInactive, "irrelevant")

	svc := NewService(repo)
	all, err := svc.ListUsers(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, UserFilter{})
	if err != nil {
		t.Fatalf("ListUsers() error = %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 users, got %d", len(all))
	}

	inactive, err := svc.ListUsers(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, UserFilter{Status: UserStatusInactive})
	if err != nil {
		t.Fatalf("ListUsers() inactive error = %v", err)
	}
	if len(inactive) != 1 || inactive[0].Email != "inactive-manager@example.com" {
		t.Fatalf("expected only inactive manager, got %#v", inactive)
	}
}

func TestUpdateUserBlocksSelfDemotionAndSelfDeactivation(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")

	svc := NewService(repo)
	managerRole := UserRoleManager
	_, err := svc.UpdateUser(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, admin.ID, UpdateUserRequest{
		Role: &managerRole,
	})
	if !errors.Is(err, ErrSelfUpdateForbidden) {
		t.Fatalf("expected ErrSelfUpdateForbidden for demotion, got %v", err)
	}

	inactiveStatus := UserStatusInactive
	_, err = svc.UpdateUser(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, admin.ID, UpdateUserRequest{
		Status: &inactiveStatus,
	})
	if !errors.Is(err, ErrSelfUpdateForbidden) {
		t.Fatalf("expected ErrSelfUpdateForbidden for deactivation, got %v", err)
	}
}

func TestDeleteUserSoftDeletesByMarkingInactive(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	manager := createTestUser(t, repo, "Manager", "manager@example.com", UserRoleManager, UserStatusActive, "irrelevant")

	svc := NewService(repo)
	if err := svc.DeleteUser(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, manager.ID); err != nil {
		t.Fatalf("DeleteUser() error = %v", err)
	}

	stored, err := repo.FindByID(context.Background(), manager.ID)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if stored.Status != UserStatusInactive {
		t.Fatalf("expected inactive status, got %s", stored.Status)
	}
}

func TestDeleteUserBlocksSelfDelete(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")

	svc := NewService(repo)
	err := svc.DeleteUser(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, admin.ID)
	if !errors.Is(err, ErrSelfUpdateForbidden) {
		t.Fatalf("expected ErrSelfUpdateForbidden, got %v", err)
	}
}

func TestUpdateUserPasswordHashesNewPassword(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	manager := createTestUser(t, repo, "Manager", "manager@example.com", UserRoleManager, UserStatusActive, "old-password")

	svc := NewService(repo)
	if err := svc.UpdateUserPassword(context.Background(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, manager.ID, UpdateUserPasswordRequest{
		Password: "NewSecurePass123",
	}); err != nil {
		t.Fatalf("UpdateUserPassword() error = %v", err)
	}

	stored, err := repo.FindByID(context.Background(), manager.ID)
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}
	if stored.PasswordHash == "NewSecurePass123" {
		t.Fatal("expected password to be hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("NewSecurePass123")); err != nil {
		t.Fatalf("expected new password hash to match: %v", err)
	}
}

func TestUpdateUserRevokesSessionsOnlyForAccessChanges(t *testing.T) {
	repo := newFakeRepository()
	admin := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	manager := createTestUser(t, repo, "Manager", "manager@example.com", UserRoleManager, UserStatusActive, "old-password")
	manager.AuthVersion = 1
	svc := NewService(repo)

	name := "Renamed Manager"
	if _, err := svc.UpdateUser(t.Context(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, manager.ID, UpdateUserRequest{Name: &name}); err != nil {
		t.Fatalf("update name: %v", err)
	}
	if manager.AuthVersion != 1 {
		t.Fatalf("expected name-only update to preserve auth version, got %d", manager.AuthVersion)
	}

	role := UserRoleAdmin
	if _, err := svc.UpdateUser(t.Context(), Actor{UserID: admin.ID, Role: UserRoleAdmin}, manager.ID, UpdateUserRequest{Role: &role}); err != nil {
		t.Fatalf("update role: %v", err)
	}
	if manager.AuthVersion != 2 {
		t.Fatalf("expected role update to increment auth version, got %d", manager.AuthVersion)
	}
}

func createTestUser(t *testing.T, repo *fakeRepository, name, email, role, status, password string) *User {
	t.Helper()

	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}
	user := &User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		Status:       status,
	}
	if err := repo.Create(context.Background(), user); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	return user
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
