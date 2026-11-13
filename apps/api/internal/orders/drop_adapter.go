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
	return dropInfoFromModel(d, err)
}

func (r *DropCampaignReader) GetDropForCheckout(ctx context.Context, dropID string) (*DropInfo, error) {
	lockingRepo, ok := r.dropsRepo.(interface {
		FindDropByIDForUpdate(context.Context, string) (*drops.Drop, error)
	})
	if !ok {
		return r.GetDrop(ctx, dropID)
	}
	d, err := lockingRepo.FindDropByIDForUpdate(ctx, dropID)
	return dropInfoFromModel(d, err)
}

func dropInfoFromModel(d *drops.Drop, err error) (*DropInfo, error) {
	if err != nil {
		return nil, err
	}
	return &DropInfo{
		ID:                       d.ID,
		Code:                     d.Code,
		Name:                     d.Name,
		Slug:                     d.Slug,
		Status:                   d.Status,
		PaymentRule:              d.PaymentRule,
		AdvanceAmount:            d.AdvanceAmount,
		StartsAt:                 d.StartsAt,
		ClosesAt:                 d.ClosesAt,
		EstimatedProductionStart: d.EstimatedProductionStart,
		EstimatedDeliveryStart:   d.EstimatedDeliveryStart,
		EstimatedDeliveryEnd:     d.EstimatedDeliveryEnd,
		CorrectionWindowMinutes:  d.CorrectionWindowMinutes,
	}, nil
}

func (r *DropCampaignReader) GetPreorderVariant(ctx context.Context, dropID, variantID string) (*PreorderVariantInfo, error) {
	dropVariant, err := r.dropsRepo.FindActiveTermVariant(ctx, dropID, variantID)
	if err != nil {
		return nil, ErrPreorderVariantUnavailable
	}
	return &PreorderVariantInfo{
		TermVariantID: dropVariant.ID, DropID: dropID, ProductID: dropVariant.ProductID, VariantID: dropVariant.VariantID,
		PreorderPrice: dropVariant.PreorderPrice, RequiredAdvance: dropVariant.RequiredAdvance,
	}, nil
}
