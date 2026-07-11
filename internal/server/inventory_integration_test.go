package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	postgresgorm "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"trendmerch-api/internal/catalog"
)

type integrationDatabase struct{ db *gorm.DB }

func (d integrationDatabase) Health() map[string]string { return map[string]string{"status": "up"} }
func (d integrationDatabase) Close() error              { return nil }
func (d integrationDatabase) DB() *gorm.DB              { return d.db }

func TestInventoryAndVariantMerchandisingHTTP(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	gin.SetMode(gin.TestMode)
	db := startServerIntegrationDatabase(t)
	ctx := t.Context()
	categoryID := "01980b53-aeaa-7000-8000-000000000071"
	productID := "01980b53-aeaa-7000-8000-000000000072"
	adminID := "01980b53-aeaa-7000-8000-000000000073"
	if err := db.Exec("INSERT INTO categories(id,name,slug,status) VALUES (?,'HTTP Catalog','http-catalog','active')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	repo := catalog.NewRepository(db)
	product := &catalog.Product{ID: productID, CategoryID: categoryID, ProductCode: "HTTPTEST", Name: "HTTP Product", Slug: "http-product", BasePrice: 50000, Status: catalog.ProductStatusDraft}
	if err := repo.CreateProduct(ctx, product); err != nil {
		t.Fatal(err)
	}
	variantID := product.Variants[0].ID

	s := &Server{db: integrationDatabase{db: db}}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", adminID); c.Next() })
	router.POST("/inventory/adjustments", s.adjustInventory)
	router.GET("/inventory/variants", s.inventoryVariants)
	router.GET("/inventory/reconciliation", s.inventoryReconciliation)
	catalogHandler := catalog.NewHandler(catalog.NewService(repo))
	router.PUT("/variants/:id/merchandising", catalogHandler.UpdateVariantMerchandising)

	adjustment := []byte(`{"variant_id":"` + variantID + `","quantity_delta":5,"reason":"initial_stock"}`)
	req := httptest.NewRequest(http.MethodPost, "/inventory/adjustments", bytes.NewReader(adjustment))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "http-initial-stock")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("adjust inventory: status=%d body=%s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/variants?limit=50", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("inventory overview: status=%d body=%s", response.Code, response.Body.String())
	}
	var overview struct {
		Total int `json:"total"`
		Data  []struct {
			VariantID         string `json:"variant_id"`
			OnHandQuantity    int    `json:"on_hand_quantity"`
			AvailableQuantity int    `json:"available_quantity"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &overview); err != nil {
		t.Fatal(err)
	}
	if overview.Total != 1 || len(overview.Data) != 1 || overview.Data[0].VariantID != variantID || overview.Data[0].OnHandQuantity != 5 || overview.Data[0].AvailableQuantity != 5 {
		t.Fatalf("unexpected overview: %#v", overview)
	}

	merchandising := []byte(`{"price_override":60000,"active":true}`)
	req = httptest.NewRequest(http.MethodPut, "/variants/"+variantID+"/merchandising", bytes.NewReader(merchandising))
	req.Header.Set("Content-Type", "application/json")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("variant merchandising: status=%d body=%s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/reconciliation", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"discrepancies":[]`) {
		t.Fatalf("healthy reconciliation: status=%d body=%s", response.Code, response.Body.String())
	}
	if err := db.Exec("DELETE FROM inventory_balances WHERE variant_id = ?", variantID).Error; err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/reconciliation", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), variantID) {
		t.Fatalf("missing-cache reconciliation: status=%d body=%s", response.Code, response.Body.String())
	}
}

func startServerIntegrationDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:16-alpine", postgres.WithDatabase("trendmerch_test"), postgres.WithUsername("trendmerch"), postgres.WithPassword("test-password"), testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second)))
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })
	connectionString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgresgorm.Open(connectionString), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.TrimPrefix(strings.SplitN(string(contents), "-- +goose Down", 2)[0], "-- +goose Up")
		if err := db.Exec(up).Error; err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(path), err)
		}
	}
	return db
}
