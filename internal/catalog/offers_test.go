package catalog

import (
	"testing"
	"time"
)

func TestResolveProductOfferUsesVariantSaleBeforeProductSale(t *testing.T) {
	now := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC)
	productSale := ProductSale{ID: "product-sale", SalePrice: 120000, Label: "Eid sale", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), Active: true}
	variantID := "variant-1"
	variantSale := ProductSale{ID: "variant-sale", VariantID: &variantID, SalePrice: 110000, Label: "Flash sale", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), Active: true}

	variantPrice := 140000
	offer := ResolveProductOffer(150000, &variantPrice, variantID, now, []ProductSale{productSale, variantSale})

	if offer.Price != 110000 || offer.CompareAtPrice == nil || *offer.CompareAtPrice != 140000 || !offer.OnSale || offer.SaleLabel != "Flash sale" {
		t.Fatalf("unexpected offer: %#v", offer)
	}
}

func TestResolveProductOfferIgnoresExpiredAndNonDiscountSales(t *testing.T) {
	now := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC)
	sales := []ProductSale{
		{SalePrice: 90000, StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(-time.Hour), Active: true},
		{SalePrice: 160000, StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), Active: true},
	}

	offer := ResolveProductOffer(150000, nil, "variant-1", now, sales)

	if offer.Price != 150000 || offer.OnSale || offer.CompareAtPrice != nil {
		t.Fatalf("unexpected offer: %#v", offer)
	}
}
