package orders

import (
	"context"

	"trendmerch-api/internal/drops"
)

type DropCampaignReader struct {
	dropsRepo drops.Repository
}

func NewDropCampaignReader(dropsRepo drops.Repository) DropReader {
	return &DropCampaignReader{dropsRepo: dropsRepo}
}

func (r *DropCampaignReader) GetDrop(ctx context.Context, dropID string) (*DropInfo, error) {
	d, err := r.dropsRepo.FindDropByID(ctx, dropID)
	if err != nil {
		return nil, err
	}
	return &DropInfo{
		ID:            d.ID,
		Code:          d.Code,
		Status:        d.Status,
		PaymentRule:   d.PaymentRule,
		AdvanceAmount: d.AdvanceAmount,
		StartsAt:      d.StartsAt,
		ClosesAt:      d.ClosesAt,
	}, nil
}

func (r *DropCampaignReader) GetPreorderVariant(ctx context.Context, dropID, variantID string) (*PreorderVariantInfo, error) {
	dropVariant, err := r.dropsRepo.FindDropVariantByDropAndVariant(ctx, dropID, variantID)
	if err != nil {
		return nil, ErrPreorderVariantUnavailable
	}
	dropProduct, err := r.dropsRepo.FindDropProductByID(ctx, dropVariant.DropProductID)
	if err != nil || dropProduct.DropID != dropID {
		return nil, ErrPreorderVariantUnavailable
	}
	return &PreorderVariantInfo{
		DropID: dropID, ProductID: dropProduct.ProductID, VariantID: dropVariant.VariantID,
		PreorderPrice: dropVariant.PreorderPrice, RequiredAdvance: dropVariant.RequiredAdvance,
	}, nil
}
