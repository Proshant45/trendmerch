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
	}, nil
}
