package orders

import (
	"context"
	"errors"

	"trendmerch-api/internal/catalog"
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
	return &CatalogVariantInfo{
		ID:             v.ID,
		ProductID:      v.ProductID,
		Size:           v.Size,
		ColorName:      v.ColorName,
		TShirtType:     v.TShirtType,
		PriceOverride:  v.PriceOverride,
		Active:         v.Active,
		AvailableStock: v.AvailableStock(),
	}, nil
}

func (r *CatalogProductReader) ReserveStock(ctx context.Context, variantID string, quantity int) error {
	return mapCatalogStockError(r.catalogRepo.ReserveStock(ctx, variantID, quantity))
}

func (r *CatalogProductReader) ReleaseStock(ctx context.Context, variantID string, quantity int) error {
	return mapCatalogStockError(r.catalogRepo.ReleaseStock(ctx, variantID, quantity))
}

func (r *CatalogProductReader) ConsumeReservedStock(ctx context.Context, variantID string, quantity int) error {
	return mapCatalogStockError(r.catalogRepo.ConsumeReservedStock(ctx, variantID, quantity))
}

func mapCatalogStockError(err error) error {
	if errors.Is(err, catalog.ErrInsufficientStock) {
		return ErrInsufficientStock
	}
	return err
}
