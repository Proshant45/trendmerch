package documents

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) WithTx(tx *gorm.DB) *Service { return NewService(tx) }

func (s *Service) GetBusinessProfile(ctx context.Context) (*BusinessProfile, error) {
	return newRepository(s.db).profile(ctx)
}

func (s *Service) UpdateBusinessProfile(ctx context.Context, input BusinessProfileInput) (*BusinessProfile, error) {
	return newRepository(s.db).upsertProfile(ctx, input)
}

func (s *Service) ListForOrder(ctx context.Context, orderID string) ([]DocumentSummary, error) {
	documents, err := newRepository(s.db).listForOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	result := make([]DocumentSummary, 0, len(documents))
	for _, document := range documents {
		result = append(result, ToSummary(document))
	}
	return result, nil
}

func (s *Service) ListForCustomerOrder(ctx context.Context, orderID, customerID string) ([]DocumentSummary, error) {
	repo := newRepository(s.db)
	owned, err := repo.customerOwnsOrder(ctx, orderID, customerID)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, ErrDocumentNotFound
	}
	return s.ListForOrder(ctx, orderID)
}

func (s *Service) Get(ctx context.Context, id string) (*Document, error) {
	return newRepository(s.db).get(ctx, id)
}

func (s *Service) GetForCustomer(ctx context.Context, id, customerID string) (*Document, error) {
	return newRepository(s.db).getForCustomer(ctx, id, customerID)
}

func (s *Service) IssueInvoice(ctx context.Context, orderID, idempotencyKey string, actor Actor) (*Document, error) {
	repo := newRepository(s.db)
	if existing, err := existingForCommand(ctx, repo, idempotencyKey, orderID, TypeInvoice, nil); err != nil || existing != nil {
		return existing, err
	}
	profile, err := repo.profile(ctx)
	if err != nil {
		return nil, err
	}
	source, err := s.loadOrderSource(ctx, orderID)
	if err != nil {
		return nil, err
	}
	paid, _, err := s.paymentTotals(ctx, orderID)
	if err != nil {
		return nil, err
	}
	snapshot := InvoiceSnapshot{
		Kind: TypeInvoice, OrderNumber: source.OrderNumber, OrderType: source.OrderType,
		Issuer: issuerSnapshot(profile), Customer: source.Customer, Lines: source.Lines,
		Totals:           TotalsSnapshot{Subtotal: source.Subtotal, Discount: source.Discount, CouponDiscount: source.CouponDiscount, DeliveryCharge: source.DeliveryCharge, CouponShippingDiscount: source.CouponShippingDiscount, RoundingAdjustment: source.RoundingAdjustment, Total: source.Total, Paid: paid, Due: max(0, source.Total-paid)},
		PaymentSchedule:  PaymentScheduleSnapshot{PaymentPlan: source.PaymentPlan, AdvanceRequired: source.AdvanceRequired, RemainingBalance: max(0, source.Total-source.AdvanceRequired), PrimaryMethod: source.PrimaryPaymentMethod, RemainingMethod: source.RemainingPaymentMethod, DropClosesAt: source.DropClosesAt, EstimatedDeliveryStart: source.EstimatedDeliveryStart, EstimatedDeliveryEnd: source.EstimatedDeliveryEnd},
		PricesIncludeVAT: true,
	}
	status := invoicePaymentStatus(source.Total, paid)
	return s.create(ctx, repo, orderID, nil, nil, TypeInvoice, status, source.Total, "", snapshot, idempotencyKey, actor)
}

func (s *Service) IssueReceipt(ctx context.Context, orderID, paymentID, purpose, idempotencyKey string, actor Actor) (*Document, error) {
	return s.issuePaymentDocument(ctx, orderID, paymentID, purpose, TypeReceipt, idempotencyKey, actor)
}

func (s *Service) IssueRefundReceipt(ctx context.Context, orderID, paymentID, purpose, idempotencyKey string, actor Actor) (*Document, error) {
	return s.issuePaymentDocument(ctx, orderID, paymentID, purpose, TypeRefundReceipt, idempotencyKey, actor)
}

func (s *Service) issuePaymentDocument(ctx context.Context, orderID, paymentID, purpose, documentType, idempotencyKey string, actor Actor) (*Document, error) {
	repo := newRepository(s.db)
	if existing, err := existingForCommand(ctx, repo, idempotencyKey, orderID, documentType, &paymentID); err != nil || existing != nil {
		return existing, err
	}
	profile, err := repo.profile(ctx)
	if err != nil {
		return nil, err
	}
	source, err := s.loadOrderSource(ctx, orderID)
	if err != nil {
		return nil, err
	}
	payment, err := s.loadPayment(ctx, orderID, paymentID)
	if err != nil {
		return nil, err
	}
	invoice, err := repo.lockInvoice(ctx, orderID)
	if err != nil && !errors.Is(err, ErrInvoiceNotFound) {
		return nil, err
	}
	paid, refunded, err := s.paymentTotals(ctx, orderID)
	if err != nil {
		return nil, err
	}
	remaining := max(0, source.Total-paid+refunded)
	var invoiceNumber string
	var parentID *string
	if invoice != nil {
		invoiceNumber = invoice.DocumentNumber
		parentID = &invoice.ID
	}
	snapshot := PaymentSnapshot{Kind: documentType, OrderNumber: source.OrderNumber, InvoiceNumber: invoiceNumber, Issuer: issuerSnapshot(profile), Customer: source.Customer, Amount: payment.Amount, Method: payment.Method, ExternalReference: payment.ExternalReference, Purpose: purpose, TotalPaid: paid - refunded, RemainingBalance: remaining}
	document, err := s.create(ctx, repo, orderID, &paymentID, parentID, documentType, StatusIssued, payment.Amount, payment.Reason, snapshot, idempotencyKey, actor)
	if err != nil {
		return nil, err
	}
	if documentType == TypeReceipt && invoice != nil {
		if err := repo.updateStatus(ctx, invoice, invoicePaymentStatus(source.Total, paid), "payment_applied", "", actor); err != nil {
			return nil, err
		}
	}
	return document, nil
}

func (s *Service) CreditInvoice(ctx context.Context, orderID string, amount int, reason, idempotencyKey string, actor Actor) (*Document, error) {
	if amount <= 0 {
		return nil, ErrInvalidDocumentAmount
	}
	repo := newRepository(s.db)
	if existing, err := existingForCommand(ctx, repo, idempotencyKey, orderID, TypeCreditNote, nil); err != nil {
		return nil, err
	} else if existing != nil {
		if existing.Amount != amount || existing.Reason != strings.TrimSpace(reason) {
			return nil, ErrDocumentConflict
		}
		return existing, nil
	}
	profile, err := repo.profile(ctx)
	if err != nil {
		return nil, err
	}
	source, err := s.loadOrderSource(ctx, orderID)
	if err != nil {
		return nil, err
	}
	invoice, err := repo.lockInvoice(ctx, orderID)
	if err != nil {
		return nil, err
	}
	var credited int
	if err := s.db.WithContext(ctx).Model(&Document{}).Where("order_id = ? AND document_type = ?", orderID, TypeCreditNote).Select("COALESCE(SUM(amount),0)").Scan(&credited).Error; err != nil {
		return nil, err
	}
	if amount > invoice.Amount-credited {
		return nil, ErrInvalidDocumentAmount
	}
	snapshot := CreditSnapshot{Kind: TypeCreditNote, OrderNumber: source.OrderNumber, InvoiceNumber: invoice.DocumentNumber, Issuer: issuerSnapshot(profile), Customer: source.Customer, Amount: amount, Reason: strings.TrimSpace(reason)}
	document, err := s.create(ctx, repo, orderID, nil, &invoice.ID, TypeCreditNote, StatusIssued, amount, reason, snapshot, idempotencyKey, actor)
	if err != nil {
		return nil, err
	}
	newStatus := StatusPartiallyCredited
	if credited+amount == invoice.Amount {
		newStatus = StatusCredited
	}
	if err := repo.updateStatus(ctx, invoice, newStatus, "credit_applied", reason, actor); err != nil {
		return nil, err
	}
	return document, nil
}

func (s *Service) EnsureCredit(ctx context.Context, orderID string, targetAmount int, reason, idempotencyKey string, actor Actor) error {
	var credited int
	if err := s.db.WithContext(ctx).Model(&Document{}).Where("order_id = ? AND document_type = ?", orderID, TypeCreditNote).Select("COALESCE(SUM(amount),0)").Scan(&credited).Error; err != nil {
		return err
	}
	if credited >= targetAmount {
		return nil
	}
	_, err := s.CreditInvoice(ctx, orderID, targetAmount-credited, reason, idempotencyKey+":credit-note", actor)
	return err
}

func (s *Service) HandleCancellation(ctx context.Context, orderID, reason, idempotencyKey string, actor Actor) error {
	repo := newRepository(s.db)
	invoice, err := repo.lockInvoice(ctx, orderID)
	if errors.Is(err, ErrInvoiceNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	source, err := s.loadOrderSource(ctx, orderID)
	if err != nil {
		return err
	}
	paid, _, err := s.paymentTotals(ctx, orderID)
	if err != nil {
		return err
	}
	if source.OrderType == "preorder" && source.ConfirmedAt == nil && paid == 0 {
		return repo.updateStatus(ctx, invoice, StatusVoid, "voided", reason, actor)
	}
	_, err = s.CreditInvoice(ctx, orderID, invoice.Amount, reason, idempotencyKey+":credit-note", actor)
	return err
}

func (s *Service) create(ctx context.Context, repo *repository, orderID string, paymentID, parentID *string, documentType, status string, amount int, reason string, snapshot any, idempotencyKey string, actor Actor) (*Document, error) {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(payload)
	now := time.Now().UTC()
	number, err := repo.nextNumber(ctx, documentType, now)
	if err != nil {
		return nil, err
	}
	document := &Document{ID: newID(), OrderID: orderID, PaymentID: paymentID, ParentDocumentID: parentID, DocumentNumber: number, DocumentType: documentType, Status: status, Currency: "BDT", Amount: amount, Reason: strings.TrimSpace(reason), Snapshot: payload, ContentHash: hex.EncodeToString(hash[:]), TemplateVersion: TemplateVersion, IdempotencyKey: idempotencyKey, IssuedAt: now, CreatedAt: now, UpdatedAt: now}
	if err := repo.create(ctx, document, actor); err != nil {
		return nil, err
	}
	return document, nil
}

type orderSource struct {
	OrderNumber, OrderType, PaymentPlan, PrimaryPaymentMethod, RemainingPaymentMethod string
	Subtotal, DeliveryCharge, Discount, CouponDiscount, CouponShippingDiscount        int
	RoundingAdjustment, Total, AdvanceRequired                                        int
	ConfirmedAt                                                                       *time.Time
	DropClosesAt, EstimatedDeliveryStart, EstimatedDeliveryEnd                        *time.Time
	Customer                                                                          CustomerSnapshot
	Lines                                                                             []LineSnapshot
}

func (s *Service) loadOrderSource(ctx context.Context, orderID string) (*orderSource, error) {
	var row struct {
		OrderNumber, CustomerName, CustomerPhoneNormalized, CustomerEmail          string
		BillingName, BillingAddress, DeliveryAddress, District, Area               string
		OrderType, PaymentPlan, PrimaryPaymentMethod, RemainingPaymentMethod       string
		Subtotal, DeliveryCharge, Discount, CouponDiscount, CouponShippingDiscount int
		RoundingAdjustment, Total, AdvanceRequired                                 int
		ConfirmedAt                                                                *time.Time
	}
	err := s.db.WithContext(ctx).Table("orders").Select(`order_number, customer_name, customer_phone_normalized, COALESCE(customer_email,'') AS customer_email,
		COALESCE(billing_name,'') AS billing_name, COALESCE(billing_address,'') AS billing_address, delivery_address, COALESCE(district,'') AS district, COALESCE(area,'') AS area,
		order_type, payment_plan, COALESCE(primary_payment_method,'') AS primary_payment_method, COALESCE(remaining_payment_method,'') AS remaining_payment_method,
		subtotal, delivery_charge, discount, coupon_discount, coupon_shipping_discount, rounding_adjustment, total, advance_required, confirmed_at`).Where("id = ?", orderID).Take(&row).Error
	if err != nil {
		return nil, err
	}
	name := firstNonEmpty(row.BillingName, row.CustomerName)
	billingAddress := firstNonEmpty(row.BillingAddress, row.DeliveryAddress)
	result := &orderSource{OrderNumber: row.OrderNumber, OrderType: row.OrderType, PaymentPlan: row.PaymentPlan, PrimaryPaymentMethod: row.PrimaryPaymentMethod, RemainingPaymentMethod: row.RemainingPaymentMethod, Subtotal: row.Subtotal, DeliveryCharge: row.DeliveryCharge, Discount: row.Discount, CouponDiscount: row.CouponDiscount, CouponShippingDiscount: row.CouponShippingDiscount, RoundingAdjustment: row.RoundingAdjustment, Total: row.Total, AdvanceRequired: row.AdvanceRequired, ConfirmedAt: row.ConfirmedAt, Customer: CustomerSnapshot{Name: name, Phone: row.CustomerPhoneNormalized, Email: row.CustomerEmail, BillingAddress: billingAddress, DeliveryAddress: row.DeliveryAddress, District: row.District, Area: row.Area}}
	if err := s.db.WithContext(ctx).Table("order_items oi").Select("oi.product_name_snapshot AS product_name, oi.variant_label_snapshot AS variant_label, COALESCE(pv.sku,'') AS sku, oi.quantity, oi.unit_price, oi.line_total").Joins("LEFT JOIN product_variants pv ON pv.id = oi.variant_id").Where("oi.order_id = ?", orderID).Order("oi.created_at, oi.id").Scan(&result.Lines).Error; err != nil {
		return nil, err
	}
	var window struct {
		ClosesAt      *time.Time
		DeliveryStart *time.Time
		DeliveryEnd   *time.Time
	}
	if row.OrderType == "preorder" {
		if err := s.db.WithContext(ctx).Table("drops d").Select("d.closes_at, d.estimated_delivery_start AS delivery_start, d.estimated_delivery_end AS delivery_end").Joins("JOIN order_items oi ON oi.drop_id = d.id").Where("oi.order_id = ?", orderID).Limit(1).Scan(&window).Error; err != nil {
			return nil, err
		}
		result.DropClosesAt, result.EstimatedDeliveryStart, result.EstimatedDeliveryEnd = window.ClosesAt, window.DeliveryStart, window.DeliveryEnd
	}
	return result, nil
}

type paymentSource struct {
	Amount                            int
	Method, ExternalReference, Reason string
}

func (s *Service) loadPayment(ctx context.Context, orderID, paymentID string) (*paymentSource, error) {
	var payment paymentSource
	err := s.db.WithContext(ctx).Table("payments").Select("amount, method, COALESCE(external_reference,'') AS external_reference, COALESCE(reason,'') AS reason").Where("id = ? AND order_id = ? AND status IN ('verified','completed')", paymentID, orderID).Take(&payment).Error
	return &payment, err
}

func (s *Service) paymentTotals(ctx context.Context, orderID string) (paid, refunded int, err error) {
	if err = s.db.WithContext(ctx).Table("payments").Where("order_id = ? AND kind = 'payment' AND status IN ('verified','completed')", orderID).Select("COALESCE(SUM(amount),0)").Scan(&paid).Error; err != nil {
		return
	}
	err = s.db.WithContext(ctx).Table("payments").Where("order_id = ? AND kind = 'refund' AND status = 'completed'", orderID).Select("COALESCE(SUM(amount),0)").Scan(&refunded).Error
	return
}

func issuerSnapshot(profile *BusinessProfile) IssuerSnapshot {
	return IssuerSnapshot{TradingName: profile.TradingName, LegalName: profile.LegalName, Address: profile.Address, Phone: profile.Phone, Email: profile.Email, LogoURL: profile.LogoURL, TaxIdentifier: profile.TaxIdentifier}
}

func invoicePaymentStatus(total, paid int) string {
	if total == 0 || paid >= total {
		return StatusPaid
	}
	if paid > 0 {
		return StatusPartiallyPaid
	}
	return StatusDue
}

func firstNonEmpty(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func existingForCommand(ctx context.Context, repo *repository, key, orderID, documentType string, paymentID *string) (*Document, error) {
	existing, err := repo.byIdempotencyKey(ctx, key)
	if err != nil || existing == nil {
		return existing, err
	}
	if existing.OrderID != orderID || existing.DocumentType != documentType || !sameOptionalID(existing.PaymentID, paymentID) {
		return nil, ErrDocumentConflict
	}
	return existing, nil
}

func sameOptionalID(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
