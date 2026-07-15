package courier

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type adminReader interface {
	Detail(context.Context, string) (*AdminDetail, error)
}

type sqlAdminReader struct{ db *gorm.DB }

func newSQLAdminReader(db *gorm.DB) adminReader { return &sqlAdminReader{db: db} }

func (r *sqlAdminReader) Detail(ctx context.Context, orderID string) (*AdminDetail, error) {
	var delivery Delivery
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).First(&delivery).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &AdminDetail{Events: []AdminEvent{}}, nil
	}
	if err != nil {
		return nil, err
	}

	var stored []Event
	if err := r.db.WithContext(ctx).Where("delivery_id = ?", delivery.ID).
		Order("COALESCE(provider_timestamp, created_at) DESC, created_at DESC").Find(&stored).Error; err != nil {
		return nil, err
	}
	events := make([]AdminEvent, len(stored))
	for i := range stored {
		e := stored[i]
		events[i] = AdminEvent{ID: e.ID, EventName: e.EventName, ProviderStatus: e.ProviderStatus, ProviderTimestamp: e.ProviderTimestamp, CollectedAmount: e.CollectedAmount, DeliveryFee: e.DeliveryFee, InvoiceID: e.InvoiceID, ReturnReference: e.ReturnReference, ReturnType: e.ReturnType, Reason: e.Reason, ProcessingState: e.ProcessingState, ProcessingError: e.ProcessingError, CreatedAt: e.CreatedAt}
	}

	type paymentStage struct{ ID, SettlementStage, ExternalReference string }
	var payments []paymentStage
	if err := r.db.WithContext(ctx).Table("payments").
		Select("id, COALESCE(settlement_stage, '') AS settlement_stage, COALESCE(external_reference, '') AS external_reference").
		Where("order_id = ? AND settlement_stage IN ('customer_collected','courier_paid_out') AND status IN ('verified','completed')", orderID).
		Order("created_at").Scan(&payments).Error; err != nil {
		return nil, err
	}
	settlement := CODSettlement{}
	for _, payment := range payments {
		switch payment.SettlementStage {
		case "customer_collected":
			settlement.CollectionRecorded = true
			settlement.CollectionPaymentID = payment.ID
			settlement.CollectionReference = payment.ExternalReference
		case "courier_paid_out":
			settlement.PayoutRecorded = true
			settlement.PayoutReference = payment.ExternalReference
		}
	}
	return &AdminDetail{Delivery: &delivery, Events: events, CODSettlement: settlement}, nil
}
