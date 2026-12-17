package orders

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"trendmerch-api/internal/customer"
	commandidempotency "trendmerch-api/internal/idempotency"
	"trendmerch-api/internal/inventory"
)

var (
	ErrCouponNotFound        = errors.New("coupon not found")
	ErrCouponInactive        = errors.New("coupon is not active")
	ErrCouponNotEligible     = errors.New("coupon is not eligible for this order")
	ErrCouponUsageExceeded   = errors.New("coupon usage limit reached")
	ErrInvalidPaymentMethod  = errors.New("invalid manual payment method")
	ErrPaymentAmountMismatch = errors.New("manual payment amount must equal the order total")
)

type ReadyStockQuoteResponse struct {
	Items                  []ReadyStockQuoteItem `json:"items"`
	Subtotal               int                   `json:"subtotal"`
	DeliveryCharge         int                   `json:"delivery_charge"`
	Discount               int                   `json:"discount"`
	CouponCode             string                `json:"coupon_code,omitempty"`
	CouponType             string                `json:"coupon_type,omitempty"`
	CouponDiscount         int                   `json:"coupon_discount"`
	CouponShippingDiscount int                   `json:"coupon_shipping_discount"`
	RoundingAdjustment     int                   `json:"rounding_adjustment"`
	Total                  int                   `json:"total"`
	AmountDue              int                   `json:"amount_due"`
	ExpiresAt              time.Time             `json:"expires_at"`
}

type ReadyStockQuoteItem struct {
	VariantID      string `json:"variant_id"`
	ProductID      string `json:"product_id"`
	ProductName    string `json:"product_name"`
	VariantLabel   string `json:"variant_label,omitempty"`
	UnitPrice      int    `json:"unit_price"`
	Quantity       int    `json:"quantity"`
	LineTotal      int    `json:"line_total"`
	AvailableStock int    `json:"available_stock"`
}

type ReadyStockCheckout interface {
	Quote(context.Context, string, ReadyStockQuoteRequest) (*ReadyStockQuoteResponse, error)
	Create(context.Context, string, string, CreateReadyStockCheckoutRequest) (*ReadyStockCheckoutConfirmationResponse, error)
}

type readyStockCheckout struct {
	db             *gorm.DB
	catalogReader  CatalogReader
	customerReader CustomerReader
}

func NewReadyStockCheckout(db *gorm.DB, catalogReader CatalogReader, customerReader CustomerReader) ReadyStockCheckout {
	return &readyStockCheckout{db: db, catalogReader: catalogReader, customerReader: customerReader}
}

type checkoutIdempotencyRecord struct {
	Key         string `gorm:"column:key;primaryKey"`
	Operation   string
	RequestHash string
	ResourceID  *string `gorm:"type:uuid"`
}

func (checkoutIdempotencyRecord) TableName() string { return "idempotency_records" }

type resolvedCheckout struct {
	expiresAt              time.Time
	items                  []OrderItem
	quoteItems             []ReadyStockQuoteItem
	subtotal               int
	deliveryCharge         int
	coupon                 *Coupon
	couponDiscount         int
	couponShippingDiscount int
	roundingAdjustment     int
	total                  int
}

func (s *readyStockCheckout) Quote(ctx context.Context, customerID string, req ReadyStockQuoteRequest) (*ReadyStockQuoteResponse, error) {
	if customerID != "" {
		if _, err := s.customerReader.GetCustomer(ctx, customerID); err != nil {
			return nil, err
		}
	}
	resolved, err := s.resolve(ctx, s.db, req.DeliveryZone, req.CouponCode, req.Items, customerID)
	if err != nil {
		return nil, err
	}
	return &ReadyStockQuoteResponse{
		Items: resolved.quoteItems, Subtotal: resolved.subtotal,
		DeliveryCharge: resolved.deliveryCharge,
		CouponCode:     couponCode(resolved.coupon), CouponType: couponType(resolved.coupon),
		CouponDiscount: resolved.couponDiscount, CouponShippingDiscount: resolved.couponShippingDiscount,
		RoundingAdjustment: resolved.roundingAdjustment, Total: resolved.total, AmountDue: resolved.total,
		ExpiresAt: resolved.expiresAt,
	}, nil
}

func (s *readyStockCheckout) Create(ctx context.Context, customerID, key string, req CreateReadyStockCheckoutRequest) (*ReadyStockCheckoutConfirmationResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	// A replay must never convert a signed-in purchase into a guest view.
	requestHash := operationRequestHash("ready_stock_checkout", struct {
		CustomerID string
		Request    CreateReadyStockCheckoutRequest
	}{customerID, req})
	var result ReadyStockCheckoutConfirmationResponse
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeCheckout, key); err != nil {
			return err
		}
		var prior checkoutIdempotencyRecord
		if err := tx.Where("key = ?", key).First(&prior).Error; err == nil {
			if prior.Operation != "checkout.create" || prior.RequestHash != requestHash || prior.ResourceID == nil {
				return inventory.ErrIdempotencyConflict
			}
			var order Order
			if err := tx.Preload("Items").First(&order, "id = ?", *prior.ResourceID).Error; err != nil {
				return err
			}
			result = ToReadyStockCheckoutConfirmationResponse(&order)
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var customerInfo *CustomerInfo
		if customerID != "" {
			info, err := s.customerReader.GetCustomer(ctx, customerID)
			if err != nil {
				return err
			}
			customerInfo = info
		} else {
			if strings.TrimSpace(req.CustomerPhoneRaw) == "" {
				return ErrInvalidPhoneNumber
			}
			info, err := s.customerReader.GetOrCreateByPhone(ctx, req.CustomerPhoneRaw, req.CustomerName)
			if err != nil {
				return err
			}
			customerInfo = info
		}
		resolved, err := s.resolve(ctx, tx, req.DeliveryZone, req.CouponCode, req.Items, customerID)
		if err != nil {
			return err
		}
		customerName := customerInfo.Name
		customerPhoneRaw := customerInfo.PhoneRaw
		customerPhoneNormalized := customerInfo.PhoneNormalized
		customerEmail := customerInfo.Email
		if strings.TrimSpace(req.CustomerName) != "" {
			customerName = strings.TrimSpace(req.CustomerName)
		}
		if strings.TrimSpace(req.CustomerPhoneRaw) != "" {
			normalized, err := customer.NormalizePhone(req.CustomerPhoneRaw)
			if err != nil {
				return err
			}
			customerPhoneRaw = strings.TrimSpace(req.CustomerPhoneRaw)
			customerPhoneNormalized = normalized
		}
		if strings.TrimSpace(req.CustomerEmail) != "" {
			customerEmail = strings.TrimSpace(req.CustomerEmail)
		}

		orderNumber, err := NewRepository(tx).NextOrderNumber(ctx)
		if err != nil {
			return err
		}
		paymentStatus := PaymentStatusUnpaid
		primaryMethod := PaymentMethodCOD
		paymentPlan := PaymentPlanCODOnly
		if req.Payment != nil {
			primaryMethod = strings.ToLower(strings.TrimSpace(req.Payment.Method))
			if primaryMethod != PaymentMethodManualBKash && primaryMethod != PaymentMethodManualNagad {
				return ErrInvalidPaymentMethod
			}
			enabled, err := NewRepository(tx).(ManualPaymentMethodReader).IsManualPaymentMethodEnabled(ctx, primaryMethod)
			if err != nil {
				return err
			}
			if !enabled {
				return ErrPaymentMethodUnavailable
			}
			paymentStatus = PaymentStatusPendingVerification
			paymentPlan = PaymentPlanFullPrepaid
		}
		customerIDCopy := customerInfo.ID
		order := &Order{
			OrderNumber: orderNumber, CustomerID: &customerIDCopy,
			CustomerName: customerName, CustomerPhoneRaw: customerPhoneRaw,
			CustomerPhoneNormalized: customerPhoneNormalized, CustomerEmail: customerEmail,
			BillingName: strings.TrimSpace(req.BillingName), BillingAddress: strings.TrimSpace(req.BillingAddress),
			DeliveryAddress: strings.TrimSpace(req.DeliveryAddress), District: strings.TrimSpace(req.District),
			Area: strings.TrimSpace(req.Area), DeliveryZone: strings.ToLower(strings.TrimSpace(req.DeliveryZone)),
			SourcePlatform: strings.TrimSpace(req.SourcePlatform), SourceRef: strings.TrimSpace(req.SourceRef),
			UtmSource: strings.TrimSpace(req.UtmSource), UtmMedium: strings.TrimSpace(req.UtmMedium),
			UtmCampaign: strings.TrimSpace(req.UtmCampaign), OrderType: OrderTypeReadyStock,
			Subtotal: resolved.subtotal, DeliveryCharge: resolved.deliveryCharge,
			CouponDiscount:         resolved.couponDiscount,
			CouponShippingDiscount: resolved.couponShippingDiscount, RoundingAdjustment: resolved.roundingAdjustment,
			Total: resolved.total, AdvanceRequired: 0, AmountDue: resolved.total,
			PaymentPlan: paymentPlan, PrimaryPaymentMethod: primaryMethod,
			PaymentStatus: paymentStatus, OrderStatus: OrderStatusPendingConfirmation,
			DeliveryStatus: DeliveryStatusNotReady, NotesCustomer: strings.TrimSpace(req.NotesCustomer),
			Items: resolved.items,
		}
		if resolved.coupon != nil {
			order.CouponID = &resolved.coupon.ID
			order.CouponCode = resolved.coupon.Code
			order.CouponType = resolved.coupon.DiscountType
		}
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		if resolved.coupon != nil {
			// Usage is consumed at confirmation, not at non-binding checkout.
			// The snapshot remains on the order so the customer sees a stable price.
			_ = resolved.coupon
		}
		if req.Payment != nil {
			status := PaymentAttemptSubmitted
			if req.Payment.Amount != resolved.total {
				status = PaymentAttemptAmountMismatch
			}
			attempt := PaymentAttempt{ID: newLifecycleID(), OrderID: order.ID, CustomerID: customerInfo.ID,
				Method: primaryMethod, Amount: req.Payment.Amount, Currency: "BDT",
				SenderPhone: strings.TrimSpace(req.Payment.SenderPhone), ExternalReference: strings.TrimSpace(req.Payment.ExternalReference),
				Status: status, IdempotencyKey: key + ":payment", RequestHash: operationRequestHash("payment_attempt", req.Payment), ActorType: "customer"}
			if err := tx.Create(&attempt).Error; err != nil {
				return err
			}
		}
		resourceID := order.ID
		if err := tx.Create(&checkoutIdempotencyRecord{Key: key, Operation: "checkout.create", RequestHash: requestHash, ResourceID: &resourceID}).Error; err != nil {
			return err
		}
		payload, _ := json.Marshal(map[string]string{"order_id": order.ID, "order_number": order.OrderNumber})
		if err := tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "OrderSubmitted", AggregateType: "order", AggregateID: order.ID, Payload: payload}).Error; err != nil {
			return err
		}
		result = ToReadyStockCheckoutConfirmationResponse(order)
		return nil
	})
	return &result, err
}

func (s *readyStockCheckout) resolve(ctx context.Context, db *gorm.DB, zone, code string, requested []ReadyStockCheckoutItemRequest, customerID string) (*resolvedCheckout, error) {
	if len(requested) == 0 {
		return nil, ErrInvalidPricing
	}
	zone = strings.ToLower(strings.TrimSpace(zone))
	deliveryCharge, err := deliveryChargeForZone(zone)
	if err != nil {
		return nil, err
	}
	items := make([]OrderItem, 0, len(requested))
	expiresAt := time.Now().UTC().Add(10 * time.Minute)
	quoteItems := make([]ReadyStockQuoteItem, 0, len(requested))
	requestedTotals := map[string]int{}
	for _, input := range requested {
		if input.Quantity <= 0 {
			return nil, ErrInvalidPricing
		}
		requestedTotals[input.VariantID] += input.Quantity
	}
	for _, input := range requested {
		variant, err := s.catalogReader.GetSellableVariant(ctx, input.VariantID)
		if err != nil {
			return nil, err
		}
		if requestedTotals[input.VariantID] > variant.AvailableStock {
			return nil, ErrInsufficientStock
		}
		product, err := s.catalogReader.GetProduct(ctx, variant.ProductID)
		if err != nil {
			return nil, err
		}
		unitPrice := product.BasePrice
		if variant.PriceOverride != nil {
			unitPrice = *variant.PriceOverride
		}
		if variant.SalePrice != nil {
			unitPrice = *variant.SalePrice
			if variant.SaleEndsAt != nil && variant.SaleEndsAt.Before(expiresAt) {
				expiresAt = *variant.SaleEndsAt
			}
		}
		lineTotal := unitPrice * input.Quantity
		productID, variantID := variant.ProductID, variant.ID
		items = append(items, OrderItem{ProductID: &productID, VariantID: &variantID, ProductNameSnapshot: product.Name, VariantLabelSnapshot: variant.CombinationLabel, TshirtTypeSnapshot: variant.TShirtTypeSnapshot, SizeSnapshot: variant.SizeSnapshot, ColorSnapshot: variant.ColorSnapshot, UnitPrice: unitPrice, Quantity: input.Quantity, LineTotal: lineTotal, FulfillmentType: "stock", UnitShippingWeightGrams: variant.ShippingWeightGrams})
		quoteItems = append(quoteItems, ReadyStockQuoteItem{VariantID: variant.ID, ProductID: variant.ProductID, ProductName: product.Name, VariantLabel: variant.CombinationLabel, UnitPrice: unitPrice, Quantity: input.Quantity, LineTotal: lineTotal, AvailableStock: variant.AvailableStock})
	}
	resolved := &resolvedCheckout{items: items, quoteItems: quoteItems, deliveryCharge: deliveryCharge}
	for _, item := range items {
		resolved.subtotal += item.LineTotal
	}
	resolved.couponDiscount, resolved.couponShippingDiscount, resolved.coupon, err = s.applyCoupon(ctx, db, code, customerID, items, resolved.deliveryCharge)
	if err != nil {
		return nil, err
	}
	if resolved.coupon != nil && resolved.coupon.EndsAt != nil && resolved.coupon.EndsAt.Before(expiresAt) {
		expiresAt = *resolved.coupon.EndsAt
	}
	resolved.expiresAt = expiresAt
	rawTotal := resolved.subtotal + resolved.deliveryCharge - resolved.couponDiscount - resolved.couponShippingDiscount
	if rawTotal < 0 {
		rawTotal = 0
	}
	resolved.total, resolved.roundingAdjustment = roundPoishaToTaka(rawTotal)
	return resolved, nil
}

func (s *readyStockCheckout) applyCoupon(ctx context.Context, db *gorm.DB, code, customerID string, items []OrderItem, delivery int) (int, int, *Coupon, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return 0, 0, nil, nil
	}
	var coupon Coupon
	if err := db.WithContext(ctx).Where("code = ?", code).First(&coupon).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, 0, nil, ErrCouponNotFound
	} else if err != nil {
		return 0, 0, nil, err
	}
	now := time.Now().UTC()
	if !coupon.Active || (coupon.StartsAt != nil && now.Before(*coupon.StartsAt)) || (coupon.EndsAt != nil && !now.Before(*coupon.EndsAt)) {
		return 0, 0, nil, ErrCouponInactive
	}
	var eligibleOrderType bool
	if err := db.WithContext(ctx).Raw(`SELECT 'ready_stock'=ANY(eligible_order_types) FROM coupons WHERE id=?`, coupon.ID).Scan(&eligibleOrderType).Error; err != nil {
		return 0, 0, nil, err
	}
	if !eligibleOrderType {
		return 0, 0, nil, ErrCouponNotEligible
	}
	var dropScopes int64
	if err := db.WithContext(ctx).Table("coupon_drop_scopes").Where("coupon_id=?", coupon.ID).Count(&dropScopes).Error; err != nil {
		return 0, 0, nil, err
	}
	if dropScopes > 0 {
		return 0, 0, nil, ErrCouponNotEligible
	}
	var productScopes int64
	if err := db.WithContext(ctx).Table("coupon_product_scopes").Where("coupon_id=?", coupon.ID).Count(&productScopes).Error; err != nil {
		return 0, 0, nil, err
	}
	eligibleSubtotal := 0
	for _, item := range items {
		if item.ProductID == nil {
			continue
		}
		if productScopes > 0 {
			var matched int64
			if err := db.WithContext(ctx).Table("coupon_product_scopes").Where("coupon_id=? AND product_id=?", coupon.ID, *item.ProductID).Count(&matched).Error; err != nil {
				return 0, 0, nil, err
			}
			if matched == 0 {
				continue
			}
		}
		eligibleSubtotal += item.LineTotal
	}
	if eligibleSubtotal < coupon.MinimumSubtotal || eligibleSubtotal == 0 {
		return 0, 0, nil, ErrCouponNotEligible
	}
	var totalUses int64
	if coupon.UsageLimit != nil {
		if err := db.WithContext(ctx).Model(&CouponRedemption{}).Where("coupon_id = ?", coupon.ID).Count(&totalUses).Error; err != nil {
			return 0, 0, nil, err
		}
		if totalUses >= int64(*coupon.UsageLimit) {
			return 0, 0, nil, ErrCouponUsageExceeded
		}
	}
	if coupon.PerCustomerLimit != nil && customerID != "" {
		var customerUses int64
		if err := db.WithContext(ctx).Model(&CouponRedemption{}).Where("coupon_id = ? AND customer_id = ?", coupon.ID, customerID).Count(&customerUses).Error; err != nil {
			return 0, 0, nil, err
		}
		if customerUses >= int64(*coupon.PerCustomerLimit) {
			return 0, 0, nil, ErrCouponUsageExceeded
		}
	}
	discount, shippingDiscount := 0, 0
	switch coupon.DiscountType {
	case CouponTypePercentage:
		discount = (eligibleSubtotal*coupon.Value + 50) / 100
		if coupon.MaxDiscount != nil && discount > *coupon.MaxDiscount {
			discount = *coupon.MaxDiscount
		}
	case CouponTypeFixed:
		discount = coupon.Value
		if discount > eligibleSubtotal {
			discount = eligibleSubtotal
		}
	case CouponTypeFreeShipping:
		shippingDiscount = delivery
	default:
		return 0, 0, nil, ErrCouponNotEligible
	}
	return discount, shippingDiscount, &coupon, nil
}

func couponCode(coupon *Coupon) string {
	if coupon == nil {
		return ""
	}
	return coupon.Code
}

func couponType(coupon *Coupon) string {
	if coupon == nil {
		return ""
	}
	return coupon.DiscountType
}

func consumeCoupon(tx *gorm.DB, order *Order) error {
	if order.CouponID == nil || strings.TrimSpace(order.CouponCode) == "" {
		return nil
	}
	var existing CouponRedemption
	if err := tx.Where("order_id = ?", order.ID).First(&existing).Error; err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	var coupon Coupon
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&coupon, "id = ?", *order.CouponID).Error; err != nil {
		return err
	}
	if coupon.UsageLimit != nil {
		var uses int64
		if err := tx.Model(&CouponRedemption{}).Where("coupon_id = ?", coupon.ID).Count(&uses).Error; err != nil {
			return err
		}
		if uses >= int64(*coupon.UsageLimit) {
			return ErrCouponUsageExceeded
		}
	}
	if coupon.PerCustomerLimit != nil && order.CustomerID != nil {
		var uses int64
		if err := tx.Model(&CouponRedemption{}).Where("coupon_id = ? AND customer_id = ?", coupon.ID, *order.CustomerID).Count(&uses).Error; err != nil {
			return err
		}
		if uses >= int64(*coupon.PerCustomerLimit) {
			return ErrCouponUsageExceeded
		}
	}
	return tx.Create(&CouponRedemption{ID: newLifecycleID(), CouponID: coupon.ID, OrderID: order.ID, CustomerID: valueOrEmpty(order.CustomerID), Code: coupon.Code, Discount: order.CouponDiscount, ShippingDiscount: order.CouponShippingDiscount}).Error
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

var _ ReadyStockCheckout = (*readyStockCheckout)(nil)
