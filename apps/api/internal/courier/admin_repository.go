package courier

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type adminReader interface {
	SummaryByOrder(context.Context, string) (*AdminSummary, error)
	DetailByID(context.Context, string) (*AdminDetail, error)
	List(context.Context, AdminListFilter) (*AdminList, error)
}

type sqlAdminReader struct{ db *gorm.DB }

func newSQLAdminReader(db *gorm.DB) adminReader { return &sqlAdminReader{db: db} }

func (r *sqlAdminReader) SummaryByOrder(ctx context.Context, orderID string) (*AdminSummary, error) {
	var delivery Delivery
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).First(&delivery).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &AdminSummary{}, nil
	}
	if err != nil {
		return nil, err
	}
	return &AdminSummary{Delivery: &delivery}, nil
}

func (r *sqlAdminReader) DetailByID(ctx context.Context, deliveryID string) (*AdminDetail, error) {
	return r.detail(ctx, "id", deliveryID)
}

func (r *sqlAdminReader) detail(ctx context.Context, column, value string) (*AdminDetail, error) {
	var delivery Delivery
	err := r.db.WithContext(ctx).Where(column+" = ?", value).First(&delivery).Error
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
		Where("order_id = ? AND settlement_stage IN ('customer_collected','courier_paid_out') AND status IN ('verified','completed')", delivery.OrderID).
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

func (r *sqlAdminReader) List(ctx context.Context, filter AdminListFilter) (*AdminList, error) {
	query := r.db.WithContext(ctx).Table("deliveries d").Joins("JOIN orders o ON o.id = d.order_id")
	if filter.Search != "" {
		pattern := "%" + filter.Search + "%"
		query = query.Where("o.order_number ILIKE ? OR o.customer_name ILIKE ? OR o.customer_phone_normalized ILIKE ? OR COALESCE(d.consignment_id, '') ILIKE ?", pattern, pattern, pattern, pattern)
	}
	if filter.BookingState != "" {
		query = query.Where("d.booking_state = ?", filter.BookingState)
	}
	if filter.ProviderStatus != "" {
		query = query.Where("d.latest_provider_status = ?", filter.ProviderStatus)
	}
	if filter.ReconciliationRequired != nil {
		query = query.Where("d.reconciliation_required = ?", *filter.ReconciliationRequired)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	page, limit := filter.Page, filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	var rows []AdminListItem
	selectSQL := `d.*, o.order_number, o.customer_name, o.customer_phone_normalized AS customer_phone,
		o.order_status, o.payment_status, o.delivery_status, o.payment_plan`
	if err := query.Select(selectSQL).Order("d.reconciliation_required DESC, d.updated_at DESC").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return &AdminList{Data: rows, Total: total, Page: page, Limit: limit}, nil
}
