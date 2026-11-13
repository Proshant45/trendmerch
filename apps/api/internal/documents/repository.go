package documents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type repository struct{ db *gorm.DB }

func newRepository(db *gorm.DB) *repository { return &repository{db: db} }

type Repository interface {
	profile(context.Context) (*BusinessProfile, error)
	upsertProfile(context.Context, BusinessProfileInput) (*BusinessProfile, error)
	manualPaymentMethods(context.Context, bool) ([]ManualPaymentMethod, error)
	upsertManualPaymentMethods(context.Context, []ManualPaymentMethodInput) ([]ManualPaymentMethod, error)
	nextNumber(context.Context, string, time.Time) (string, error)
	create(context.Context, *Document, Actor) error
	byIdempotencyKey(context.Context, string) (*Document, error)
	invoiceForOrder(context.Context, string) (*Document, error)
	updateStatus(context.Context, *Document, string, string, string, Actor) error
	listForOrder(context.Context, string) ([]Document, error)
	get(context.Context, string) (*Document, error)
	lockInvoice(context.Context, string) (*Document, error)
	creditedTotal(context.Context, string) (int, error)
}

func (r *repository) manualPaymentMethods(ctx context.Context, enabledOnly bool) ([]ManualPaymentMethod, error) {
	var methods []ManualPaymentMethod
	query := r.db.WithContext(ctx).Order("method")
	if enabledOnly {
		query = query.Where("enabled = ?", true)
	}
	if err := query.Find(&methods).Error; err != nil {
		return nil, err
	}
	return methods, nil
}

func (r *repository) upsertManualPaymentMethods(ctx context.Context, inputs []ManualPaymentMethodInput) ([]ManualPaymentMethod, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, input := range inputs {
			method := ManualPaymentMethod{
				Method: input.Method, Enabled: input.Enabled, DisplayLabel: input.DisplayLabel,
				Destination: input.Destination, Instructions: input.Instructions,
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "method"}},
				DoUpdates: clause.AssignmentColumns([]string{"enabled", "display_label", "destination", "instructions", "updated_at"}),
			}).Create(&method).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.manualPaymentMethods(ctx, false)
}

func (r *repository) profile(ctx context.Context) (*BusinessProfile, error) {
	var profile BusinessProfile
	err := r.db.WithContext(ctx).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrBusinessProfileIncomplete
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(profile.TradingName) == "" || strings.TrimSpace(profile.Address) == "" || strings.TrimSpace(profile.Phone) == "" || profile.Currency != "BDT" || profile.Timezone != "Asia/Dhaka" {
		return nil, ErrBusinessProfileIncomplete
	}
	return &profile, nil
}

func (r *repository) upsertProfile(ctx context.Context, input BusinessProfileInput) (*BusinessProfile, error) {
	input.TradingName = strings.TrimSpace(input.TradingName)
	input.Address = strings.TrimSpace(input.Address)
	input.Phone = strings.TrimSpace(input.Phone)
	if input.TradingName == "" || input.Address == "" || input.Phone == "" {
		return nil, ErrBusinessProfileIncomplete
	}
	var existing BusinessProfile
	err := r.db.WithContext(ctx).First(&existing).Error
	now := time.Now().UTC()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		existing = BusinessProfile{ID: newID(), Currency: "BDT", Timezone: "Asia/Dhaka", CreatedAt: now}
	} else if err != nil {
		return nil, err
	}
	existing.TradingName = input.TradingName
	existing.LegalName = strings.TrimSpace(input.LegalName)
	existing.Address = input.Address
	existing.Phone = input.Phone
	existing.Email = strings.TrimSpace(input.Email)
	existing.LogoURL = strings.TrimSpace(input.LogoURL)
	existing.TaxIdentifier = strings.TrimSpace(input.TaxIdentifier)
	existing.TradeLicenseNumber = strings.TrimSpace(input.TradeLicenseNumber)
	if len([]rune(existing.TradeLicenseNumber)) > 160 {
		return nil, ErrInvalidDocumentAmount
	}
	existing.TaxInvoiceEnabled = false
	existing.Currency = "BDT"
	existing.Timezone = "Asia/Dhaka"
	existing.UpdatedAt = now
	if err := r.db.WithContext(ctx).Save(&existing).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

func (r *repository) nextNumber(ctx context.Context, documentType string, issuedAt time.Time) (string, error) {
	location, _ := time.LoadLocation("Asia/Dhaka")
	year := issuedAt.In(location).Year()
	var value int64
	err := r.db.WithContext(ctx).Raw(`
		INSERT INTO financial_document_counters (document_type, document_year, last_value)
		VALUES (?, ?, 1)
		ON CONFLICT (document_type, document_year) DO UPDATE
		SET last_value = financial_document_counters.last_value + 1
		RETURNING last_value
	`, documentType, year).Scan(&value).Error
	if err != nil {
		return "", err
	}
	prefixes := map[string]string{TypeInvoice: "INV", TypeReceipt: "RCP", TypeCreditNote: "CRN", TypeRefundReceipt: "RFR"}
	prefix, ok := prefixes[documentType]
	if !ok {
		return "", ErrDocumentConflict
	}
	return fmt.Sprintf("TM-%s-%d-%06d", prefix, year, value), nil
}

func (r *repository) create(ctx context.Context, document *Document, actor Actor) error {
	if err := r.db.WithContext(ctx).Create(document).Error; err != nil {
		return err
	}
	event := documentEvent{ID: newID(), DocumentID: document.ID, EventType: "issued", ToStatus: document.Status, ActorType: actorType(actor.Type), OccurredAt: document.IssuedAt}
	if actor.ID != "" {
		event.ActorID = &actor.ID
	}
	if err := r.db.WithContext(ctx).Create(&event).Error; err != nil {
		return err
	}
	return r.publish(ctx, issuedEventType(document.DocumentType), document, "issued", actor)
}

func (r *repository) byIdempotencyKey(ctx context.Context, key string) (*Document, error) {
	var document Document
	err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&document).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &document, err
}

func (r *repository) invoiceForOrder(ctx context.Context, orderID string) (*Document, error) {
	var document Document
	err := r.db.WithContext(ctx).Where("order_id = ? AND document_type = ?", orderID, TypeInvoice).First(&document).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvoiceNotFound
	}
	return &document, err
}

func (r *repository) updateStatus(ctx context.Context, document *Document, status, eventType, reason string, actor Actor) error {
	if document.Status == status {
		return nil
	}
	from := document.Status
	now := time.Now().UTC()
	updates := map[string]any{"status": status, "updated_at": now}
	if status == StatusVoid {
		updates["voided_at"] = now
	}
	if status == StatusReversed {
		updates["reversed_at"] = now
	}
	result := r.db.WithContext(ctx).Model(&Document{}).Where("id = ? AND status = ?", document.ID, from).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrDocumentConflict
	}
	document.Status = status
	document.UpdatedAt = now
	if status == StatusVoid {
		document.VoidedAt = &now
	}
	if status == StatusReversed {
		document.ReversedAt = &now
	}
	event := documentEvent{ID: newID(), DocumentID: document.ID, EventType: eventType, FromStatus: from, ToStatus: status, Reason: reason, ActorType: actorType(actor.Type), OccurredAt: now}
	if actor.ID != "" {
		event.ActorID = &actor.ID
	}
	if err := r.db.WithContext(ctx).Create(&event).Error; err != nil {
		return err
	}
	return r.publish(ctx, "FinancialDocumentStatusChanged", document, eventType, actor)
}

func (r *repository) publish(ctx context.Context, eventType string, document *Document, action string, actor Actor) error {
	payload, err := json.Marshal(map[string]any{
		"document_id":     document.ID,
		"document_number": document.DocumentNumber,
		"document_type":   document.DocumentType,
		"order_id":        document.OrderID,
		"payment_id":      document.PaymentID,
		"status":          document.Status,
		"action":          action,
		"actor_type":      actorType(actor.Type),
	})
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Create(&documentOutboxEvent{
		ID:            newID(),
		EventType:     eventType,
		AggregateType: "financial_document",
		AggregateID:   document.ID,
		Payload:       payload,
		OccurredAt:    time.Now().UTC(),
	}).Error
}

func issuedEventType(documentType string) string {
	switch documentType {
	case TypeInvoice:
		return "InvoiceIssued"
	case TypeReceipt:
		return "ReceiptIssued"
	case TypeCreditNote:
		return "CreditNoteIssued"
	case TypeRefundReceipt:
		return "RefundReceiptIssued"
	default:
		return "FinancialDocumentIssued"
	}
}

func (r *repository) listForOrder(ctx context.Context, orderID string) ([]Document, error) {
	var documents []Document
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Order("issued_at, id").Find(&documents).Error
	return documents, err
}

func (r *repository) get(ctx context.Context, id string) (*Document, error) {
	var document Document
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&document).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDocumentNotFound
	}
	return &document, err
}

func (r *repository) lockInvoice(ctx context.Context, orderID string) (*Document, error) {
	var invoice Document
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_id = ? AND document_type = ?", orderID, TypeInvoice).First(&invoice).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrInvoiceNotFound
	}
	return &invoice, err
}

func (r *repository) creditedTotal(ctx context.Context, orderID string) (int, error) {
	var credited int
	err := r.db.WithContext(ctx).Model(&Document{}).Where("order_id = ? AND document_type = ?", orderID, TypeCreditNote).Select("COALESCE(SUM(amount),0)").Scan(&credited).Error
	return credited, err
}

type documentEvent struct {
	ID         string `gorm:"type:uuid;primaryKey"`
	DocumentID string `gorm:"type:uuid;not null"`
	EventType  string
	FromStatus string
	ToStatus   string
	Reason     string
	ActorType  string
	ActorID    *string `gorm:"type:uuid"`
	OccurredAt time.Time
}

func (documentEvent) TableName() string { return "financial_document_events" }

type documentOutboxEvent struct {
	ID            string `gorm:"type:uuid;primaryKey"`
	EventType     string
	AggregateType string
	AggregateID   string `gorm:"type:uuid"`
	Payload       []byte `gorm:"type:jsonb"`
	OccurredAt    time.Time
}

func (documentOutboxEvent) TableName() string { return "outbox_events" }

func newID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}

func actorType(value string) string {
	switch value {
	case "customer", "admin", "courier", "system":
		return value
	default:
		return "system"
	}
}
