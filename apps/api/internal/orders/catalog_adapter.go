package orders

import (
	"context"
	"time"
	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/inventory"
)

type CatalogProductReader struct {
	catalogRepo catalog.Repository
	offerReader catalog.OfferReader
}

func NewCatalogProductReader(catalogRepo catalog.Repository) CatalogReader {
	return &CatalogProductReader{catalogRepo: catalogRepo, offerReader: catalog.NewOfferReader(catalogRepo)}
}

func (r *CatalogProductReader) GetProduct(ctx context.Context, productID string) (*CatalogProductInfo, error) {
	p, err := r.catalogRepo.FindProductByID(ctx, productID)
	if err != nil {
		return nil, ErrProductNotFound
	}
	return &CatalogProductInfo{
		ID:        p.ID,
		Name:      p.Name,
		BasePrice: p.BasePrice,
		Status:    p.Status,
	}, nil
}

func (r *CatalogProductReader) GetVariant(ctx context.Context, variantID string) (*CatalogVariantInfo, error) {
	v, err := r.catalogRepo.FindVariantByID(ctx, variantID)
	if err != nil {
		return nil, ErrProductNotFound
	}
	var presentation struct {
		Combination string
		Size        string
		Color       string
		TShirtType  string
	}
	if err := r.catalogRepo.DB().WithContext(ctx).Raw(`SELECT
		COALESCE(string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order, pov.sort_order),'Default') AS combination,
		COALESCE(max(pov.label) FILTER (WHERE lower(po.name)='size'),'') AS size,
		COALESCE(max(pov.label) FILTER (WHERE lower(po.name)='color'),'') AS color,
		COALESCE(max(pov.label) FILTER (WHERE lower(po.name) IN ('t-shirt type','tshirt type','fit')),'') AS tshirt_type
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=?`, variantID).Scan(&presentation).Error; err != nil {
		return nil, err
	}
	var available int
	if err := r.catalogRepo.DB().WithContext(ctx).Raw(`SELECT COALESCE(GREATEST(0,on_hand_quantity-reserved_quantity),0)
		FROM inventory_balances WHERE variant_id=? AND location_id=?`, variantID, inventory.DefaultLocationID).Scan(&available).Error; err != nil {
		return nil, err
	}
	offer, err := r.offerReader.ResolveVariantOffer(ctx, v.ID, time.Now().UTC())
	if err != nil {
		return nil, ErrProductNotFound
	}
	var salePrice *int
	if offer.OnSale {
		price := offer.Price
		salePrice = &price
	}
	return &CatalogVariantInfo{
		ID:                  v.ID,
		ProductID:           v.ProductID,
		SKU:                 v.SKU,
		CombinationLabel:    presentation.Combination,
		SizeSnapshot:        presentation.Size,
		ColorSnapshot:       presentation.Color,
		TShirtTypeSnapshot:  presentation.TShirtType,
		PriceOverride:       v.PriceOverride,
		SalePrice:           salePrice,
		SaleEndsAt:          offer.SaleEndsAt,
		Active:              v.Active,
		AvailableStock:      available,
		ShippingWeightGrams: v.ShippingWeightGrams,
	}, nil
}

func (r *CatalogProductReader) GetSellableVariant(ctx context.Context, variantID string) (*CatalogVariantInfo, error) {
	sellable, err := r.catalogRepo.VariantIsSellable(ctx, variantID)
	if err != nil {
		return nil, err
	}
	if !sellable {
		return nil, ErrCatalogItemUnsellable
	}
	variant, err := r.GetVariant(ctx, variantID)
	if err != nil {
		return nil, err
	}
	return variant, nil
}
