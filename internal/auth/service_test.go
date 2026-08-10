package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type fakeUserStore struct {
	users map[string]*UserCredentials
}

type fakeCustomerPrincipalStore struct {
	principal Principal
	active    bool
}

func (s *fakeCustomerPrincipalStore) FindCustomerPrincipal(context.Context, string) (Principal, bool, error) {
	return s.principal, s.active, nil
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

func (s *fakeUserStore) FindCredentialsByID(ctx context.Context, userID string) (*UserCredentials, error) {
	for _, user := range s.users {
		if user.ID == userID {
			return user, nil
		}
	}
	return nil, ErrUserNotFound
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

func TestMiddlewareRejectsTokenAfterStaffAccountIsDeactivated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := newFakeUserStore()
	jwtManager, err := NewJWTManager("test-secret", time.Hour)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}
	addTestUser(t, users, "admin@trendmerch.local", "correct-password", "active")
	user := users.users["admin@trendmerch.local"]
	token, err := jwtManager.Generate(user.Principal())
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	user.Status = "inactive"
	user.CanAuthenticate = false

	router := gin.New()
	router.Use(Middleware(jwtManager, NewService(users, jwtManager)))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected inactive staff token to be rejected, got %d", rec.Code)
	}
}

func TestMiddlewareRejectsTokenAfterStaffCredentialsChange(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := newFakeUserStore()
	jwtManager, _ := NewJWTManager("test-secret", time.Hour)
	addTestUser(t, users, "admin@trendmerch.local", "correct-password", "active")
	user := users.users["admin@trendmerch.local"]
	token, err := jwtManager.Generate(user.Principal())
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	user.AuthVersion++

	router := gin.New()
	router.Use(Middleware(jwtManager, NewService(users, jwtManager)))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected stale staff token to be rejected, got %d", rec.Code)
	}
}

func TestMiddlewareValidatesCustomerVersionAndAcceptsSessionCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	users := newFakeUserStore()
	jwtManager, _ := NewJWTManager("test-secret", time.Hour)
	principal := Principal{UserID: "customer-1", Email: "customer@example.com", Phone: "+8801712345678", Type: PrincipalTypeCustomer, AuthVersion: 2}
	token, err := jwtManager.Generate(principal)
	if err != nil {
		t.Fatal(err)
	}
	customers := &fakeCustomerPrincipalStore{principal: principal, active: true}

	router := gin.New()
	router.Use(Middleware(jwtManager, NewService(users, jwtManager, customers)))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "trendmerch_customer_session", Value: token})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected current customer cookie to authenticate, got %d", rec.Code)
	}

	customers.principal.AuthVersion++
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected stale customer token rejection, got %d", rec.Code)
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
		AuthVersion:     1,
	}
}
