package orders

import "context"

type ShippingWeightSnapshotRepairer interface {
	BackfillMissing(ctx context.Context, orderID string) (bool, error)
}

type shippingWeightSnapshotRepairer struct {
	repository ShippingWeightSnapshotRepository
}

func NewShippingWeightSnapshotRepairer(repository ShippingWeightSnapshotRepository) ShippingWeightSnapshotRepairer {
	return &shippingWeightSnapshotRepairer{repository: repository}
}

// BackfillMissing repairs orders created before shipping weights were introduced.
// The repository preserves every weight already snapshotted onto an order item.
func (s *shippingWeightSnapshotRepairer) BackfillMissing(ctx context.Context, orderID string) (bool, error) {
	return s.repository.BackfillMissingShippingWeightSnapshots(ctx, orderID)
}
