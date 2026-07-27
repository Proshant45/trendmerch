package catalog

import (
	"encoding/json"
	"strings"
	"testing"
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

func TestPublicProductResponseIncludesSafeSEOAndVariantContext(t *testing.T) {
	root := Category{ID: "root", Name: "Clothing", Slug: "clothing"}
	category := Category{ID: "leaf", Name: "T-shirts", Slug: "t-shirts"}
	value := ProductOptionValue{
		ID: "black", ProductOptionID: "color", Label: "Black", SwatchHex: "#000000",
		SortOrder: 1, Active: true,
	}
	product := &Product{
		ProductCode:       "TM-0001",
		Category:          &category,
		CategoryAncestors: []Category{root},
		Options: []ProductOption{{
			ID: "color", ProductID: "product-1", Name: "Color", PresentationType: "color",
			SortOrder: 0, Active: true, Values: []ProductOptionValue{value},
		}},
		Variants: []ProductVariant{{
			ID: "variant-1", SKU: "TM-0001-BLK", Active: true,
			OptionValues: []ProductOptionValue{value},
		}},
	}

	response := ToPublicProductResponse(product)
	if response.ProductCode != "TM-0001" {
		t.Fatalf("expected stable product code, got %q", response.ProductCode)
	}
	if response.Category == nil || response.Category.Slug != "t-shirts" || len(response.Category.Ancestors) != 1 || response.Category.Ancestors[0].Slug != "clothing" {
		t.Fatalf("unexpected category trail: %+v", response.Category)
	}
	if len(response.Options) != 1 || response.Options[0].PresentationType != "color" {
		t.Fatalf("unexpected public options: %+v", response.Options)
	}
	if len(response.Variants) != 1 || len(response.Variants[0].OptionValues) != 1 {
		t.Fatalf("unexpected public variants: %+v", response.Variants)
	}
	publicValue := response.Variants[0].OptionValues[0]
	if publicValue.OptionName != "Color" || publicValue.PresentationType != "color" {
		t.Fatalf("variant value lost option semantics: %+v", publicValue)
	}

	payload, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"active"`, `"created_at"`, `"updated_at"`} {
		if strings.Contains(string(payload), field) {
			t.Fatalf("public option contract leaked %s: %s", field, payload)
		}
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

func TestVariantResponsesDoNotExposeLegacyIdentityOrStockFields(t *testing.T) {
	payload, err := json.Marshal(ToVariantResponse(&ProductVariant{}, 0))
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"size", "color_name", "color_hex", "tshirt_type", "stock_quantity", "reserved_quantity"} {
		if strings.Contains(string(payload), `"`+field+`"`) {
			t.Fatalf("variant response leaked legacy field %q: %s", field, payload)
		}
	}
}
