package drops

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateDropHandlerReturnsCreated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	pr := newFakeProductReader()
	handler := NewHandler(NewService(repo, pr))
	router := gin.New()
	router.POST("/drops", handler.CreateDrop)

	body := `{"name":"Summer Collection 2026"}`
	req := httptest.NewRequest(http.MethodPost, "/drops", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp DropResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Code != "DROP-001" {
		t.Errorf("expected code DROP-001, got %s", resp.Code)
	}
	if resp.Slug != "summer-collection-2026" {
		t.Errorf("expected slug summer-collection-2026, got %s", resp.Slug)
	}
}

func TestGetDropHandlerReturnsDetailWithProducts(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Test"})
	svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{ProductID: "prod-1"})

	handler := NewHandler(svc)
	router := gin.New()
	router.GET("/drops/:id", handler.GetDrop)

	req := httptest.NewRequest(http.MethodGet, "/drops/"+created.ID, nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp PublicDropResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Products) != 1 {
		t.Errorf("expected 1 product, got %d", len(resp.Products))
	}
}

func TestGetCurrentPublicDropHandlerReturnsLiveCampaign(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)
	created, err := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Public Drop"})
	if err != nil {
		t.Fatalf("creating drop: %v", err)
	}
	repo.drops[created.ID].Status = DropStatusLive

	handler := NewHandler(svc)
	router := gin.New()
	router.GET("/drops/current", handler.GetCurrentPublicDrop)

	req := httptest.NewRequest(http.MethodGet, "/drops/current", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp DropDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if resp.ID != created.ID || resp.Status != DropStatusLive {
		t.Fatalf("expected live drop %s, got %#v", created.ID, resp)
	}
}

func TestUpdateDropStatusHandlerReturnsErrorForInvalidTransition(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	pr := newFakeProductReader()
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Test"})

	handler := NewHandler(svc)
	router := gin.New()
	router.PUT("/drops/:id/status", handler.UpdateDropStatus)

	body := `{"status":"closed"}`
	req := httptest.NewRequest(http.MethodPut, "/drops/"+created.ID+"/status", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAddDropProductHandlerReturnsConflictForDuplicate(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	pr := newFakeProductReader()
	pr.addProduct("prod-1", "Product 1", "product-1", 500)
	svc := NewService(repo, pr)

	created, _ := svc.CreateDrop(t.Context(), CreateDropRequest{Name: "Test"})
	svc.AddDropProduct(t.Context(), created.ID, AddDropProductRequest{ProductID: "prod-1"})

	handler := NewHandler(svc)
	router := gin.New()
	router.POST("/drops/:id/products", handler.AddDropProduct)

	body := `{"product_id":"prod-1"}`
	req := httptest.NewRequest(http.MethodPost, "/drops/"+created.ID+"/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d: %s", rec.Code, rec.Body.String())
	}
}
