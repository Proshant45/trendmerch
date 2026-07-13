package drops

import (
	"context"

	"trendmerch-api/internal/catalog"
)

// CatalogProductReader adapts the catalog.Repository to the drops.ProductReader interface.
// This keeps the drops module decoupled from catalog service logic while allowing
// product validation and display data enrichment.
type CatalogProductReader struct {
	catalogRepo catalog.Repository
}

func NewCatalogProductReader(catalogRepo catalog.Repository) ProductReader {
	return &CatalogProductReader{catalogRepo: catalogRepo}
}

func (r *CatalogProductReader) FindProductByID(ctx context.Context, id string) (*ProductSummary, error) {
	p, err := r.catalogRepo.FindProductByID(ctx, id)
	if err != nil {
		return nil, ErrProductNotFound
	}

	return &ProductSummary{
		ID:        p.ID,
		Name:      p.Name,
		Slug:      p.Slug,
		BasePrice: p.BasePrice,
		Status:    p.Status,
	}, nil
}

func (r *CatalogProductReader) FindVariantByID(ctx context.Context, id string) (*VariantSummary, error) {
	v, err := r.catalogRepo.FindVariantByID(ctx, id)
	if err != nil {
		return nil, ErrDropVariantNotFound
	}

	return &VariantSummary{
		ID: v.ID, ProductID: v.ProductID, SKU: v.SKU, Active: v.Active,
	}, nil
}
