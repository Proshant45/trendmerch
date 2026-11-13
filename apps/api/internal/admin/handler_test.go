package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateUserHandlerReturnsCreatedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	adminUser := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	handler := NewHandler(NewService(repo))
	router := newAdminUserRouter(adminUser.ID, UserRoleAdmin, handler)

	body := `{"name":"Manager User","email":"manager@example.com","password":"SecurePass123","role":"manager"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Email != "manager@example.com" {
		t.Fatalf("expected manager@example.com, got %s", resp.Email)
	}
	if resp.Status != UserStatusActive {
		t.Fatalf("expected active status, got %s", resp.Status)
	}
}

func TestCreateUserHandlerMapsDuplicateEmailToConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	adminUser := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	createTestUser(t, repo, "Existing", "manager@example.com", UserRoleManager, UserStatusInactive, "irrelevant")
	handler := NewHandler(NewService(repo))
	router := newAdminUserRouter(adminUser.ID, UserRoleAdmin, handler)

	body := `{"name":"Manager User","email":"manager@example.com","password":"SecurePass123","role":"manager"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateUserPasswordHandlerReturnsNoContent(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	adminUser := createTestUser(t, repo, "Admin", "admin@trendmerch.local", UserRoleAdmin, UserStatusActive, "irrelevant")
	manager := createTestUser(t, repo, "Manager", "manager@example.com", UserRoleManager, UserStatusActive, "old-password")
	handler := NewHandler(NewService(repo))
	router := newAdminUserRouter(adminUser.ID, UserRoleAdmin, handler)

	body := `{"password":"NewSecurePass123"}`
	req := httptest.NewRequest(http.MethodPut, "/users/"+manager.ID+"/password", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d: %s", rec.Code, rec.Body.String())
	}
}

func newAdminUserRouter(actorID string, actorRole string, handler *Handler) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", actorID)
		c.Set("user_role", actorRole)
		c.Next()
	})
	router.POST("/users", handler.CreateUser)
	router.PUT("/users/:id/password", handler.UpdateUserPassword)
	return router
}

func TestPermissionMiddlewareUsesCurrentActiveUserPermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newFakeRepository()
	user := createTestUser(t, repo, "Admin", "permission@example.test", UserRoleAdmin, UserStatusActive, "irrelevant")
	handler := NewHandler(NewService(repo))
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", user.ID); c.Next() })
	router.GET("/protected", handler.RequirePermission(PermissionCatalogManage), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	check := func(want int) {
		t.Helper()
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/protected", nil))
		if response.Code != want {
			t.Fatalf("status=%d want=%d", response.Code, want)
		}
	}
	check(http.StatusForbidden)
	repo.permissions[user.ID] = []string{PermissionCatalogManage}
	check(http.StatusNoContent)
	repo.permissions[user.ID] = nil
	check(http.StatusForbidden)
	repo.permissions[user.ID] = []string{PermissionCatalogManage}
	repo.users[user.Email].Status = UserStatusInactive
	check(http.StatusForbidden)
}
