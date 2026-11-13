package catalog

import (
	"context"
	"time"
)

type OfferReader interface {
	ResolveVariantOffer(ctx context.Context, variantID string, at time.Time) (ProductOffer, error)
}

type repositoryOfferReader struct{ repo Repository }

func NewOfferReader(repo Repository) OfferReader { return &repositoryOfferReader{repo: repo} }

func (r *repositoryOfferReader) ResolveVariantOffer(ctx context.Context, variantID string, at time.Time) (ProductOffer, error) {
	variant, err := r.repo.FindVariantByID(ctx, variantID)
	if err != nil {
		return ProductOffer{}, err
	}
	product, err := r.repo.FindProductByID(ctx, variant.ProductID)
	if err != nil {
		return ProductOffer{}, err
	}
	return ResolveProductOffer(product.BasePrice, variant.PriceOverride, variant.ID, at, product.Sales), nil
}

// ResolveProductOffer returns the storefront price at a point in time. A
// variant-targeted sale takes precedence over a product-wide sale. Sales that
// do not reduce the ordinary resolved variant price are intentionally ignored.
func ResolveProductOffer(basePrice int, variantPrice *int, variantID string, at time.Time, sales []ProductSale) ProductOffer {
	regularPrice := basePrice
	if variantPrice != nil {
		regularPrice = *variantPrice
	}
	offer := ProductOffer{Price: regularPrice}
	var selected *ProductSale
	for i := range sales {
		sale := &sales[i]
		if !sale.Active || at.Before(sale.StartsAt) || !at.Before(sale.EndsAt) || sale.SalePrice >= regularPrice {
			continue
		}
		if sale.VariantID != nil && *sale.VariantID != variantID {
			continue
		}
		if selected == nil || (sale.VariantID != nil && selected.VariantID == nil) ||
			(sale.VariantID == nil && selected.VariantID == nil && sale.SalePrice < selected.SalePrice) ||
			(sale.VariantID != nil && selected.VariantID != nil && sale.SalePrice < selected.SalePrice) {
			selected = sale
		}
	}
	if selected == nil {
		return offer
	}
	compareAt := regularPrice
	offer.Price = selected.SalePrice
	offer.CompareAtPrice = &compareAt
	offer.OnSale = true
	offer.DiscountAmount = regularPrice - selected.SalePrice
	offer.DiscountPercentage = (offer.DiscountAmount*100 + regularPrice/2) / regularPrice
	offer.SaleLabel = selected.Label
	offer.SaleEndsAt = &selected.EndsAt
	return offer
}
