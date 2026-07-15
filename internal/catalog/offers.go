package catalog

import "time"

// ResolveProductOffer returns the storefront price at a point in time. A
// variant-targeted sale takes precedence over a product-wide sale. Sales that
// do not reduce the ordinary resolved variant price are intentionally ignored.
func ResolveProductOffer(basePrice, variantPrice int, variantID string, at time.Time, sales []ProductSale) ProductOffer {
	regularPrice := basePrice
	if variantPrice >= 0 {
		regularPrice = variantPrice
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
