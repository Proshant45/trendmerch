package catalog

import (
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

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
