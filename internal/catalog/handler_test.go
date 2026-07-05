package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateCategoryHandlerAllowsOmittedSlug(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	handler := NewHandler(NewService(repo))
	router := gin.New()
	router.POST("/categories", handler.CreateCategory)

	req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(`{"name":"T-Shirts & Tops"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp CategoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Slug != "t-shirts-tops" {
		t.Errorf("expected generated slug t-shirts-tops, got %s", resp.Slug)
	}
}

func TestCreateProductHandlerAllowsOmittedSlugAndIntegerPrice(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	svc := NewService(repo)
	cat, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Gents"})
	if err != nil {
		t.Fatalf("unexpected error creating category: %v", err)
	}

	handler := NewHandler(svc)
	router := gin.New()
	router.POST("/products", handler.CreateProduct)

	body := `{"category_id":"` + cat.ID + `","name":"Classic Black T-Shirt","base_price":550}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp ProductResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Slug != "classic-black-t-shirt" {
		t.Errorf("expected generated slug classic-black-t-shirt, got %s", resp.Slug)
	}
	if resp.BasePrice != 550 {
		t.Errorf("expected base price 550, got %d", resp.BasePrice)
	}
}

func TestCreateProductHandlerRejectsFractionalPrice(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	svc := NewService(repo)
	cat, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Gents"})
	if err != nil {
		t.Fatalf("unexpected error creating category: %v", err)
	}

	handler := NewHandler(svc)
	router := gin.New()
	router.POST("/products", handler.CreateProduct)

	body := `{"category_id":"` + cat.ID + `","name":"Classic Black T-Shirt","base_price":550.50}`
	req := httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
	}
}
