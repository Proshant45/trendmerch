package orders

import (
	"context"
	"time"
	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/inventory"
)

type CatalogProductReader struct {
	catalogRepo catalog.Repository
}

func NewCatalogProductReader(catalogRepo catalog.Repository) CatalogReader {
	return &CatalogProductReader{catalogRepo: catalogRepo}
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
	var combination string
	if err := r.catalogRepo.DB().WithContext(ctx).Raw(`SELECT COALESCE(string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order, pov.sort_order),'Default')
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=?`, variantID).Scan(&combination).Error; err != nil {
		return nil, err
	}
	var sales []catalog.ProductSale
	if err := r.catalogRepo.DB().WithContext(ctx).Where("product_id = ? AND active = true AND starts_at <= ? AND ends_at > ?", v.ProductID, time.Now().UTC(), time.Now().UTC()).Find(&sales).Error; err != nil {
		return nil, err
	}
	product, err := r.catalogRepo.FindProductByID(ctx, v.ProductID)
	if err != nil {
		return nil, ErrProductNotFound
	}
	variantPrice := -1
	if v.PriceOverride != nil {
		variantPrice = *v.PriceOverride
	}
	offer := catalog.ResolveProductOffer(product.BasePrice, variantPrice, v.ID, time.Now().UTC(), sales)
	var salePrice *int
	if offer.OnSale {
		price := offer.Price
		salePrice = &price
	}
	return &CatalogVariantInfo{
		ID:               v.ID,
		ProductID:        v.ProductID,
		SKU:              v.SKU,
		CombinationLabel: combination,
		Size:             v.Size,
		ColorName:        v.ColorName,
		TShirtType:       v.TShirtType,
		PriceOverride:    v.PriceOverride,
		SalePrice:        salePrice,
		Active:           v.Active,
		AvailableStock:   v.AvailableStock(),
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
	var balance struct {
		OnHand   int
		Reserved int
	}
	if err := r.catalogRepo.DB().WithContext(ctx).Table("inventory_balances").
		Select("on_hand_quantity AS on_hand, reserved_quantity AS reserved").
		Where("variant_id = ? AND location_id = ?", variantID, inventory.DefaultLocationID).
		Scan(&balance).Error; err != nil {
		return nil, err
	}
	variant.AvailableStock = balance.OnHand - balance.Reserved
	if variant.AvailableStock < 0 {
		variant.AvailableStock = 0
	}
	return variant, nil
}
