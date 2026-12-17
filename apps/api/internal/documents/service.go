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

type Service struct {
	repository Repository
	sources    SourceReader
}

func NewService(db *gorm.DB) *Service {
	return &Service{repository: newRepository(db), sources: newSourceReader(db)}
}

func (s *Service) WithTx(tx *gorm.DB) *Service { return NewService(tx) }

func (s *Service) GetBusinessProfile(ctx context.Context) (*BusinessProfile, error) {
	return s.repository.profile(ctx)
}

func (s *Service) UpdateBusinessProfile(ctx context.Context, input BusinessProfileInput) (*BusinessProfile, error) {
	return s.repository.upsertProfile(ctx, input)
}

func (s *Service) ListPublicManualPaymentMethods(ctx context.Context) ([]PublicManualPaymentMethod, error) {
	methods, err := s.repository.manualPaymentMethods(ctx, false)
	if err != nil {
		return nil, err
	}
	return toPublicManualPaymentMethods(methods), nil
}

func toPublicManualPaymentMethods(methods []ManualPaymentMethod) []PublicManualPaymentMethod {
	result := make([]PublicManualPaymentMethod, 0, len(methods))
	for _, method := range methods {
		if !method.Enabled {
			continue
		}
		result = append(result, PublicManualPaymentMethod{
			Method: method.Method, DisplayLabel: method.DisplayLabel,
			Destination: method.Destination, Instructions: method.Instructions,
		})
	}
	return result
}

func (s *Service) ListAdminManualPaymentMethods(ctx context.Context) ([]ManualPaymentMethod, error) {
	return s.repository.manualPaymentMethods(ctx, false)
}

func (s *Service) UpdateManualPaymentMethods(ctx context.Context, input ManualPaymentMethodsInput) ([]ManualPaymentMethod, error) {
	methods, err := normalizeManualPaymentMethods(input.Methods)
	if err != nil {
		return nil, err
	}
	return s.repository.upsertManualPaymentMethods(ctx, methods)
}

func normalizeManualPaymentMethods(inputs []ManualPaymentMethodInput) ([]ManualPaymentMethodInput, error) {
	if len(inputs) != 2 {
		return nil, ErrInvalidPaymentConfiguration
	}
	seen := map[string]bool{}
	for index := range inputs {
		input := &inputs[index]
		input.Method = strings.ToLower(strings.TrimSpace(input.Method))
		input.DisplayLabel = strings.TrimSpace(input.DisplayLabel)
		input.Destination = strings.TrimSpace(input.Destination)
		input.Instructions = strings.TrimSpace(input.Instructions)
		if (input.Method != ManualPaymentBKash && input.Method != ManualPaymentNagad) || seen[input.Method] || input.DisplayLabel == "" {
			return nil, ErrInvalidPaymentConfiguration
		}
		seen[input.Method] = true
		if input.Enabled && !validBangladeshWallet(input.Destination) {
			return nil, ErrInvalidPaymentConfiguration
		}
		if input.Destination != "" && !validBangladeshWallet(input.Destination) {
			return nil, ErrInvalidPaymentConfiguration
		}
	}
	return inputs, nil
}

func validBangladeshWallet(value string) bool {
	normalized := strings.NewReplacer(" ", "", "-", "").Replace(value)
	if strings.HasPrefix(normalized, "+88") {
		normalized = strings.TrimPrefix(normalized, "+88")
	} else if strings.HasPrefix(normalized, "88") {
		normalized = strings.TrimPrefix(normalized, "88")
	}
	if len(normalized) != 11 || !strings.HasPrefix(normalized, "01") || normalized[2] < '3' || normalized[2] > '9' {
		return false
	}
	for _, char := range normalized {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func (s *Service) ListForOrder(ctx context.Context, orderID string) ([]DocumentSummary, error) {
	documents, err := s.repository.listForOrder(ctx, orderID)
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
	owned, err := s.sources.customerOwnsOrder(ctx, orderID, customerID)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, ErrDocumentNotFound
	}
	return s.ListForOrder(ctx, orderID)
}

func (s *Service) Get(ctx context.Context, id string) (*Document, error) {
	return s.repository.get(ctx, id)
}

func (s *Service) GetForCustomer(ctx context.Context, id, customerID string) (*Document, error) {
	document, err := s.repository.get(ctx, id)
	if err != nil {
		return nil, err
	}
	owned, err := s.sources.customerOwnsOrder(ctx, document.OrderID, customerID)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, ErrDocumentNotFound
	}
	return document, nil
}

func (i *InvoiceSnapshot) normalizeDiscount() {
	t := &i.Totals
	if i.OrderType == "ready_stock" && t.Discount == t.CouponDiscount && t.Subtotal+t.DeliveryCharge-t.CouponDiscount-t.CouponShippingDiscount+t.RoundingAdjustment == t.Total {
		t.Discount = 0
	}
}

func (s *Service) IssueInvoice(ctx context.Context, orderID, idempotencyKey string, actor Actor) (*Document, error) {
	repo := s.repository
	if existing, err := existingForCommand(ctx, repo, idempotencyKey, orderID, TypeInvoice, nil); err != nil || existing != nil {
		return existing, err
	}
	profile, err := repo.profile(ctx)
	if err != nil {
		return nil, err
	}
	source, err := s.sources.loadOrderSource(ctx, orderID)
	if err != nil {
		return nil, err
	}
	paid, _, err := s.sources.paymentTotals(ctx, orderID)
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
	snapshot.normalizeDiscount()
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
	repo := s.repository
	if existing, err := existingForCommand(ctx, repo, idempotencyKey, orderID, documentType, &paymentID); err != nil || existing != nil {
		return existing, err
	}
	profile, err := repo.profile(ctx)
	if err != nil {
		return nil, err
	}
	source, err := s.sources.loadOrderSource(ctx, orderID)
	if err != nil {
		return nil, err
	}
	payment, err := s.sources.loadPayment(ctx, orderID, paymentID)
	if err != nil {
		return nil, err
	}
	invoice, err := repo.lockInvoice(ctx, orderID)
	if err != nil && !errors.Is(err, ErrInvoiceNotFound) {
		return nil, err
	}
	paid, refunded, err := s.sources.paymentTotals(ctx, orderID)
	if err != nil {
		return nil, err
	}
	remaining := max(0, source.Total-paid+refunded)
	if invoice != nil {
		credited, err := repo.creditedTotal(ctx, orderID)
		if err != nil {
			return nil, err
		}
		remaining = max(0, invoice.Amount-credited-paid+refunded)
	}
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
	repo := s.repository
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
	source, err := s.sources.loadOrderSource(ctx, orderID)
	if err != nil {
		return nil, err
	}
	invoice, err := repo.lockInvoice(ctx, orderID)
	if err != nil {
		return nil, err
	}
	credited, err := repo.creditedTotal(ctx, orderID)
	if err != nil {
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
	if _, err := s.repository.invoiceForOrder(ctx, orderID); errors.Is(err, ErrInvoiceNotFound) {
		if _, issueErr := s.IssueInvoice(ctx, orderID, idempotencyKey+":invoice", actor); issueErr != nil {
			return issueErr
		}
	} else if err != nil {
		return err
	}
	credited, err := s.repository.creditedTotal(ctx, orderID)
	if err != nil {
		return err
	}
	if credited >= targetAmount {
		return nil
	}
	_, err = s.CreditInvoice(ctx, orderID, targetAmount-credited, reason, idempotencyKey+":credit-note", actor)
	return err
}

func (s *Service) HandleCancellation(ctx context.Context, orderID, reason, idempotencyKey string, actor Actor) error {
	repo := s.repository
	source, err := s.sources.loadOrderSource(ctx, orderID)
	if err != nil {
		return err
	}
	paid, _, err := s.sources.paymentTotals(ctx, orderID)
	if err != nil {
		return err
	}
	invoice, err := repo.lockInvoice(ctx, orderID)
	if errors.Is(err, ErrInvoiceNotFound) {
		if paid == 0 {
			return nil
		}
		if _, issueErr := s.IssueInvoice(ctx, orderID, idempotencyKey+":invoice-for-cancellation", actor); issueErr != nil {
			return issueErr
		}
		invoice, err = repo.lockInvoice(ctx, orderID)
	}
	if err != nil {
		return err
	}
	if source.OrderType == "preorder" && source.ConfirmedAt == nil && paid == 0 {
		return repo.updateStatus(ctx, invoice, StatusVoid, "voided", reason, actor)
	}
	credited, err := repo.creditedTotal(ctx, orderID)
	if err != nil {
		return err
	}
	remaining := invoice.Amount - credited
	if remaining <= 0 {
		return nil
	}
	_, err = s.CreditInvoice(ctx, orderID, remaining, reason, idempotencyKey+":credit-note", actor)
	return err
}

func (s *Service) create(ctx context.Context, repo Repository, orderID string, paymentID, parentID *string, documentType, status string, amount int, reason string, snapshot any, idempotencyKey string, actor Actor) (*Document, error) {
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

func existingForCommand(ctx context.Context, repo Repository, key, orderID, documentType string, paymentID *string) (*Document, error) {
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
