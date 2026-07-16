package catalog

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestPublicProductContentDoesNotExposePersistenceFields(t *testing.T) {
	product := &Product{ContentSections: []ProductContentSection{{ID: "section-1", ProductID: "product-1", SectionType: "care", Title: "Care", Body: "Wash cold", SortOrder: 0}}}
	payload, err := json.Marshal(ToPublicProductResponse(product))
	if err != nil {
		t.Fatal(err)
	}
	text := string(payload)
	if strings.Contains(text, "product_id") || strings.Contains(text, "created_at") || strings.Contains(text, "updated_at") {
		t.Fatalf("public content leaked persistence fields: %s", text)
	}
}

func TestAdminProductContentAndSalesDoNotExposePersistenceTimestamps(t *testing.T) {
	section := ProductContentSection{ID: "section-1", ProductID: "product-1", SectionType: "care", Title: "Care", Body: "Wash cold"}
	sale := ProductSale{ID: "sale-1", ProductID: "product-1", SalePrice: 100}
	payload, err := json.Marshal([]any{ToProductContentSectionResponse(&section), ToProductSaleResponse(&sale)})
	if err != nil {
		t.Fatal(err)
	}
	text := string(payload)
	if strings.Contains(text, "created_at") || strings.Contains(text, "updated_at") {
		t.Fatalf("nested DTO leaked persistence timestamps: %s", text)
	}
}

func TestAdminProductResponseIncludesSellingMode(t *testing.T) {
	response := ToProductResponse(&Product{SellingMode: "preorder"})

	if response.SellingMode != "preorder" {
		t.Fatalf("expected selling mode %q, got %q", "preorder", response.SellingMode)
	}
}

func TestPublicProductResponseIncludesSellingMode(t *testing.T) {
	for _, mode := range []string{"ready_stock", "preorder", "unavailable"} {
		response := ToPublicProductResponse(&Product{SellingMode: mode})
		if response.SellingMode != mode {
			t.Fatalf("expected public selling mode %q, got %q", mode, response.SellingMode)
		}
	}
}

func TestProductVariantTShirtTypeColumnMatchesMigration(t *testing.T) {
	parsed, err := schema.Parse(&ProductVariant{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("failed to parse product variant schema: %v", err)
	}

	field := parsed.LookUpField("TShirtType")
	if field == nil {
		t.Fatal("expected ProductVariant.TShirtType to be present in GORM schema")
	}
	if field.DBName != "tshirt_type" {
		t.Fatalf("expected TShirtType database column tshirt_type, got %s", field.DBName)
	}
}
