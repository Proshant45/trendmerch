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

func TestPublicListProductsReturnsActiveProductsWithAvailabilitySummary(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	svc := NewService(repo)
	cat, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Gents"})
	if err != nil {
		t.Fatalf("unexpected category error: %v", err)
	}
	active, err := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: cat.ID, Name: "Active Tee", BasePrice: intPtr(600)})
	if err != nil {
		t.Fatalf("unexpected active product error: %v", err)
	}
	repo.variants["default-"+active.ID].AvailableStock = 5
	if _, err := svc.CreateProductImage(t.Context(), active.ID, CreateProductImageRequest{ObjectKey: "products/" + active.ID + "/primary.webp", URL: "https://example.test/primary.webp", ImageType: ProductImageTypeMockup, IsPrimary: true}); err != nil {
		t.Fatalf("unexpected image error: %v", err)
	}
	paused, err := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: cat.ID, Name: "Paused Tee", BasePrice: intPtr(700)})
	if err != nil {
		t.Fatalf("unexpected paused product error: %v", err)
	}
	if _, err := svc.UpdateProduct(t.Context(), paused.ID, UpdateProductRequest{Status: stringPtr(ProductStatusPaused)}); err != nil {
		t.Fatalf("unexpected paused update error: %v", err)
	}
	if _, err := svc.UpdateProduct(t.Context(), active.ID, UpdateProductRequest{Status: stringPtr(ProductStatusActive)}); err != nil {
		t.Fatalf("unexpected active update error: %v", err)
	}

	handler := NewHandler(svc)
	router := gin.New()
	router.GET("/products", handler.ListPublicProducts)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp PublicProductListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Total != 1 || len(resp.Data) != 1 {
		t.Fatalf("expected one active public product, got total=%d len=%d", resp.Total, len(resp.Data))
	}
	if resp.Data[0].Slug != "active-tee" {
		t.Fatalf("expected active product slug, got %s", resp.Data[0].Slug)
	}
	if resp.Data[0].ProductCode == "" {
		t.Fatal("expected public product code")
	}
	if resp.Data[0].Category == nil || resp.Data[0].Category.Slug != "gents" {
		t.Fatalf("expected public category context, got %+v", resp.Data[0].Category)
	}
	if !resp.Data[0].Availability.Available {
		t.Error("expected product to be available")
	}
	if resp.Data[0].Availability.AvailableStockTotal != 5 {
		t.Errorf("expected available stock 5, got %d", resp.Data[0].Availability.AvailableStockTotal)
	}
	if resp.Data[0].Availability.VariantCount != 1 || resp.Data[0].Availability.AvailableVariantCount != 1 {
		t.Errorf("unexpected availability counts: %+v", resp.Data[0].Availability)
	}
}

func TestPublicGetProductBySlugRejectsNonActiveProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	svc := NewService(repo)
	cat, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Gents"})
	if err != nil {
		t.Fatalf("unexpected category error: %v", err)
	}
	product, err := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: cat.ID, Name: "Draft Tee", BasePrice: intPtr(600)})
	if err != nil {
		t.Fatalf("unexpected product error: %v", err)
	}
	if product.Status != ProductStatusDraft {
		t.Fatalf("expected draft product, got %s", product.Status)
	}

	handler := NewHandler(svc)
	router := gin.New()
	router.GET("/products/:slug", handler.GetPublicProductBySlug)

	req := httptest.NewRequest(http.MethodGet, "/products/draft-tee", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPublicListProductsParsesCategorySlugFeaturedSearchAndPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := newFakeRepository()
	svc := NewService(repo)
	gents, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Gents"})
	if err != nil {
		t.Fatalf("unexpected gents category error: %v", err)
	}
	womens, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Womens"})
	if err != nil {
		t.Fatalf("unexpected womens category error: %v", err)
	}
	featured, err := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: gents.ID, Name: "Dhaka Graphic Tee", BasePrice: intPtr(600), IsFeatured: true})
	if err != nil {
		t.Fatalf("unexpected featured product error: %v", err)
	}
	other, err := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: womens.ID, Name: "Dhaka Crop Tee", BasePrice: intPtr(650), IsFeatured: true})
	if err != nil {
		t.Fatalf("unexpected other product error: %v", err)
	}
	for _, product := range []*ProductResponse{featured, other} {
		if _, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{ObjectKey: "products/" + product.ID + "/primary.webp", URL: "https://example.test/" + product.ID + ".webp", ImageType: ProductImageTypeMockup, IsPrimary: true}); err != nil {
			t.Fatalf("unexpected image error: %v", err)
		}
	}
	if _, err := svc.UpdateProduct(t.Context(), featured.ID, UpdateProductRequest{Status: stringPtr(ProductStatusActive)}); err != nil {
		t.Fatalf("unexpected featured update error: %v", err)
	}
	if _, err := svc.UpdateProduct(t.Context(), other.ID, UpdateProductRequest{Status: stringPtr(ProductStatusActive)}); err != nil {
		t.Fatalf("unexpected other update error: %v", err)
	}

	handler := NewHandler(svc)
	router := gin.New()
	router.GET("/products", handler.ListPublicProducts)

	req := httptest.NewRequest(http.MethodGet, "/products?category_slug=gents&featured=true&search=graphic&page=1&limit=10&sort=name_asc&selling_mode=ready_stock", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp PublicProductListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Page != 1 || resp.Limit != 10 {
		t.Fatalf("expected parsed pagination page=1 limit=10, got page=%d limit=%d", resp.Page, resp.Limit)
	}
	if resp.Total != 1 || len(resp.Data) != 1 || resp.Data[0].Slug != "dhaka-graphic-tee" {
		t.Fatalf("expected only gents featured graphic product, got total=%d data=%+v", resp.Total, resp.Data)
	}
	if repo.lastPublicProductFilter.SellingMode != PublicProductSellingModeReadyStock {
		t.Fatalf("expected ready-stock selling mode filter, got %q", repo.lastPublicProductFilter.SellingMode)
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

func TestUpdateProductVariantsShippingWeightHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newFakeRepository()
	svc := NewService(repo)
	category, _ := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Shipping"})
	price := 50000
	product, _ := svc.CreateProduct(t.Context(), CreateProductRequest{CategoryID: category.ID, Name: "Weighted Tee", BasePrice: &price})
	handler := NewHandler(svc)
	router := gin.New()
	router.PUT("/products/:id/variants/shipping-weight", handler.UpdateProductVariantsShippingWeight)

	t.Run("updates all variants", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/products/"+product.ID+"/variants/shipping-weight", strings.NewReader(`{"shipping_weight_grams":650}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("expected status 204, got %d: %s", rec.Code, rec.Body.String())
		}
		variants, _ := svc.ListVariants(t.Context(), product.ID)
		if len(variants) == 0 || variants[0].ShippingWeightGrams == nil || *variants[0].ShippingWeightGrams != 650 {
			t.Fatalf("weight was not updated: %#v", variants)
		}
	})

	t.Run("rejects invalid weight", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/products/"+product.ID+"/variants/shipping-weight", strings.NewReader(`{"shipping_weight_grams":0}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("returns not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/products/missing/variants/shipping-weight", strings.NewReader(`{"shipping_weight_grams":650}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d: %s", rec.Code, rec.Body.String())
		}
	})
}
