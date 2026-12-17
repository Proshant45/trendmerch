package orders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	commandidempotency "trendmerch-api/internal/idempotency"
)

type Repository interface {
	// Orders
	CreateOrder(ctx context.Context, o *Order) error
	FindOrderByID(ctx context.Context, id string) (*Order, error)
	FindOrderByIDForUpdate(ctx context.Context, id string) (*Order, error)
	FindOrderByNumber(ctx context.Context, number string) (*Order, error)
	ListOrders(ctx context.Context, filter OrderFilter) (int64, []Order, error)
	UpdateOrder(ctx context.Context, o *Order) error
	UpdatePendingOrder(ctx context.Context, o *Order) error
	HasNoPaymentActivity(ctx context.Context, orderID string) (bool, error)
	NextOrderNumber(ctx context.Context) (string, error)
	FindCheckoutIdempotency(ctx context.Context, key string) (*checkoutIdempotencyRecord, error)
	CreateCheckoutIdempotency(ctx context.Context, record *checkoutIdempotencyRecord) error
	LockIdempotency(ctx context.Context, scope, key string) error
}

type ShippingWeightSnapshotRepository interface {
	BackfillMissingShippingWeightSnapshots(ctx context.Context, orderID string) (bool, error)
}

type PreorderPromotionRepository interface {
	ResolvePreorderCoupon(context.Context, *Order, string, time.Time) error
	RecordPreorderCoupon(context.Context, *Order) error
}

func (r *SQLRepository) ResolvePreorderCoupon(ctx context.Context, order *Order, code string, now time.Time) error {
	code = strings.ToUpper(strings.TrimSpace(code))
	var coupon Coupon
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("code=?", code).First(&coupon).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrCouponNotFound
	} else if err != nil {
		return err
	}
	if !coupon.Active || (coupon.StartsAt != nil && now.Before(*coupon.StartsAt)) || (coupon.EndsAt != nil && !now.Before(*coupon.EndsAt)) {
		return ErrCouponInactive
	}
	var eligible bool
	if err := r.db.WithContext(ctx).Raw(`SELECT 'preorder'=ANY(eligible_order_types) FROM coupons WHERE id=?`, coupon.ID).Scan(&eligible).Error; err != nil || !eligible {
		if err != nil {
			return err
		}
		return ErrCouponNotEligible
	}
	var dropID string
	for _, item := range order.Items {
		if item.DropID != nil {
			dropID = *item.DropID
			break
		}
	}
	var dropScopes int64
	if err := r.db.WithContext(ctx).Table("coupon_drop_scopes").Where("coupon_id=?", coupon.ID).Count(&dropScopes).Error; err != nil {
		return err
	}
	if dropScopes > 0 {
		var matched int64
		if err := r.db.WithContext(ctx).Table("coupon_drop_scopes").Where("coupon_id=? AND drop_id=?", coupon.ID, dropID).Count(&matched).Error; err != nil {
			return err
		}
		if matched == 0 {
			return ErrCouponNotEligible
		}
	}
	var productScopes int64
	if err := r.db.WithContext(ctx).Table("coupon_product_scopes").Where("coupon_id=?", coupon.ID).Count(&productScopes).Error; err != nil {
		return err
	}
	eligibleSubtotal := 0
	for _, item := range order.Items {
		if item.ProductID == nil {
			continue
		}
		if productScopes > 0 {
			var matched int64
			if err := r.db.WithContext(ctx).Table("coupon_product_scopes").Where("coupon_id=? AND product_id=?", coupon.ID, *item.ProductID).Count(&matched).Error; err != nil {
				return err
			}
			if matched == 0 {
				continue
			}
		}
		eligibleSubtotal += item.LineTotal
	}
	if eligibleSubtotal < coupon.MinimumSubtotal || eligibleSubtotal == 0 {
		return ErrCouponNotEligible
	}
	if coupon.UsageLimit != nil {
		var uses int64
		if err := r.db.WithContext(ctx).Model(&CouponRedemption{}).Where("coupon_id=?", coupon.ID).Count(&uses).Error; err != nil {
			return err
		}
		if uses >= int64(*coupon.UsageLimit) {
			return ErrCouponUsageExceeded
		}
	}
	if coupon.PerCustomerLimit != nil && order.CustomerID != nil {
		var uses int64
		if err := r.db.WithContext(ctx).Model(&CouponRedemption{}).Where("coupon_id=? AND customer_id=?", coupon.ID, *order.CustomerID).Count(&uses).Error; err != nil {
			return err
		}
		if uses >= int64(*coupon.PerCustomerLimit) {
			return ErrCouponUsageExceeded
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
		shippingDiscount = order.DeliveryCharge
	default:
		return ErrCouponNotEligible
	}
	rawTotal := order.Subtotal + order.DeliveryCharge - order.Discount - discount - shippingDiscount
	if rawTotal < 0 {
		rawTotal = 0
	}
	order.Total, order.RoundingAdjustment = roundPoishaToTaka(rawTotal)
	order.CouponDiscount, order.CouponShippingDiscount = discount, shippingDiscount
	order.CouponID, order.CouponCode, order.CouponType = &coupon.ID, coupon.Code, coupon.DiscountType
	if order.PaymentPlan == PaymentPlanFullPrepaid || order.PaymentPlan == PaymentPlanManualFull {
		order.AdvanceRequired = order.Total
	} else if coupon.ReducesRequiredAdvance {
		order.AdvanceRequired -= discount
		if order.AdvanceRequired < 0 {
			order.AdvanceRequired = 0
		}
	}
	if order.AdvanceRequired > order.Total {
		order.AdvanceRequired = order.Total
	}
	order.AmountDue = order.Total
	return nil
}

func (r *SQLRepository) RecordPreorderCoupon(ctx context.Context, order *Order) error {
	if order.CouponID == nil {
		return nil
	}
	return r.db.WithContext(ctx).Create(&CouponRedemption{ID: uuid.NewString(), CouponID: *order.CouponID, OrderID: order.ID, CustomerID: valueOrEmpty(order.CustomerID), Code: order.CouponCode, Discount: order.CouponDiscount, ShippingDiscount: order.CouponShippingDiscount}).Error
}

func (r *SQLRepository) FindCheckoutIdempotency(ctx context.Context, key string) (*checkoutIdempotencyRecord, error) {
	var record checkoutIdempotencyRecord
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *SQLRepository) CreateCheckoutIdempotency(ctx context.Context, record *checkoutIdempotencyRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *SQLRepository) IsManualPaymentMethodEnabled(ctx context.Context, method string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("manual_payment_methods").
		Where("method = ? AND enabled = ?", method, true).Count(&count).Error
	return count == 1, err
}

type SQLRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &SQLRepository{db: db}
}

func NewShippingWeightSnapshotRepository(db *gorm.DB) ShippingWeightSnapshotRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) BackfillMissingShippingWeightSnapshots(ctx context.Context, orderID string) (bool, error) {
	result := r.db.WithContext(ctx).Exec(`
		UPDATE order_items AS item
		SET unit_shipping_weight_grams = variant.shipping_weight_grams
		FROM product_variants AS variant
		WHERE item.order_id = ?
		  AND item.variant_id = variant.id
		  AND item.unit_shipping_weight_grams IS NULL
		  AND variant.shipping_weight_grams IS NOT NULL`, orderID)
	return result.RowsAffected > 0, result.Error
}

// --- Orders ---

func (r *SQLRepository) CreateOrder(ctx context.Context, o *Order) error {
	if err := r.db.WithContext(ctx).Create(o).Error; err != nil {
		if isUniqueViolation(err, "order_number") {
			return ErrDuplicateOrderNum
		}
		return err
	}
	return nil
}

const orderWithCancellation = "orders.*, EXISTS (SELECT 1 FROM preorder_cancellation_requests r WHERE r.order_id=orders.id AND r.status='pending') AS cancellation_pending"

func (r *SQLRepository) FindOrderByID(ctx context.Context, id string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).Select(orderWithCancellation).
		Preload("Items").
		Where("id = ?", id).
		First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *SQLRepository) FindOrderByIDForUpdate(ctx context.Context, id string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Preload("Items").
		Where("id = ?", id).
		First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *SQLRepository) FindOrderByNumber(ctx context.Context, number string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).
		Preload("Items").
		Where("order_number = ?", number).
		First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *SQLRepository) ListOrders(ctx context.Context, filter OrderFilter) (int64, []Order, error) {
	var count int64
	var orders []Order
	query := r.db.WithContext(ctx).Model(&Order{})

	if filter.OrderStatus != "" {
		query = query.Where("order_status = ?", filter.OrderStatus)
	}
	if filter.PaymentStatus != "" {
		query = query.Where("payment_status = ?", filter.PaymentStatus)
	}
	if filter.OrderType != "" {
		query = query.Where("order_type = ?", filter.OrderType)
	}
	if filter.CustomerID != "" {
		query = query.Where("customer_id = ?", filter.CustomerID)
	}
	if filter.Search != "" {
		search := "%" + strings.ToLower(strings.TrimSpace(filter.Search)) + "%"
		query = query.Where("LOWER(order_number) LIKE ? OR LOWER(customer_name) LIKE ? OR customer_phone_normalized LIKE ?", search, search, search)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, nil, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	listQuery := query.Select(orderWithCancellation).
		Order("created_at desc").
		Limit(limit).
		Offset(offset)
	if filter.CustomerID != "" {
		listQuery = listQuery.Preload("Items")
	}
	err := listQuery.Find(&orders).Error
	if err != nil {
		return 0, nil, err
	}

	return count, orders, nil
}

func (r *SQLRepository) UpdateOrder(ctx context.Context, o *Order) error {
	// GORM's Save updates all fields. We also wrap this in transactional updates for safety.
	if err := r.db.WithContext(ctx).Save(o).Error; err != nil {
		if isUniqueViolation(err, "order_number") {
			return ErrDuplicateOrderNum
		}
		return err
	}
	return nil
}

func (r *SQLRepository) UpdatePendingOrder(ctx context.Context, o *Order) error {
	updates := map[string]any{
		"customer_name": o.CustomerName, "customer_phone_raw": o.CustomerPhoneRaw,
		"customer_phone_normalized": o.CustomerPhoneNormalized, "customer_email": o.CustomerEmail,
		"billing_name": o.BillingName, "billing_address": o.BillingAddress,
		"delivery_address": o.DeliveryAddress, "district": o.District, "area": o.Area,
		"delivery_zone": o.DeliveryZone, "delivery_charge": o.DeliveryCharge,
		"discount": o.Discount, "coupon_shipping_discount": o.CouponShippingDiscount, "total": o.Total, "rounding_adjustment": o.RoundingAdjustment,
		"advance_required": o.AdvanceRequired, "amount_due": o.AmountDue,
		"payment_plan": o.PaymentPlan, "primary_payment_method": o.PrimaryPaymentMethod,
		"remaining_payment_method": o.RemainingPaymentMethod,
		"notes_customer":           o.NotesCustomer, "notes_admin": o.NotesAdmin,
		"updated_at": time.Now().UTC(),
	}
	result := r.db.WithContext(ctx).Model(&Order{}).
		Where("id = ? AND order_status = ?", o.ID, OrderStatusPendingConfirmation).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrOrderNotModifiable
	}
	return nil
}

func (r *SQLRepository) NextOrderNumber(ctx context.Context) (string, error) {
	now := time.Now().In(time.FixedZone("BDT", 6*3600)) // Bangladesh Local Time
	dateStr := now.Format("060102")                     // YYMMDD format
	dateKey := now.Format("2006-01-02")
	prefix := fmt.Sprintf("TM-%s-%%", dateStr)

	var value int64
	err := r.db.WithContext(ctx).Raw(`
		WITH existing AS (
			SELECT COALESCE(MAX(CAST(substring(order_number FROM '^TM-[0-9]{6}-([0-9]+)$') AS bigint)), 0) AS last_value
			FROM orders
			WHERE order_number LIKE ?
)
		INSERT INTO order_number_counters (order_date, last_value)
		SELECT ?::date, existing.last_value + 1 FROM existing
		ON CONFLICT (order_date) DO UPDATE
		SET last_value = order_number_counters.last_value + 1
		RETURNING last_value
	`, prefix, dateKey).Scan(&value).Error
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("TM-%s-%04d", dateStr, value), nil
}

func (r *SQLRepository) LockIdempotency(ctx context.Context, scope, key string) error {
	return commandidempotency.Lock(ctx, r.db, scope, key)
}

// --- Helpers ---

func isUniqueViolation(err error, constraintHint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	if constraintHint == "" {
		return true
	}
	return strings.Contains(pgErr.ConstraintName, constraintHint)
}

// Apply the same ledger checks to staff repricing and automatic expiry.
func (r *SQLRepository) ordersWithoutPaymentActivity(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Model(&Order{}).
		Where("NOT EXISTS (SELECT 1 FROM payments p WHERE p.order_id=orders.id AND p.kind='payment' AND p.status IN ('verified','completed'))").
		Where("NOT EXISTS (SELECT 1 FROM payment_attempts a WHERE a.order_id=orders.id AND a.status IN ?)", []string{PaymentAttemptSubmitted, PaymentAttemptAmountMismatch})
}

func (r *SQLRepository) HasNoPaymentActivity(ctx context.Context, orderID string) (bool, error) {
	var count int64
	err := r.ordersWithoutPaymentActivity(ctx).Where("id=?", orderID).Count(&count).Error
	return count == 1, err
}

func (r *SQLRepository) expirableOrders(ctx context.Context, olderThan time.Time) *gorm.DB {
	return r.ordersWithoutPaymentActivity(ctx).
		Where("order_type = ? AND order_status = ? AND created_at < ?", OrderTypeReadyStock, OrderStatusPendingConfirmation, olderThan).
		Where("payment_status IN ?", []string{PaymentStatusUnpaid, PaymentStatusRejected})
}

func (r *SQLRepository) expireOrder(ctx context.Context, id string, olderThan time.Time) (bool, error) {
	now := time.Now().UTC()
	result := r.expirableOrders(ctx, olderThan).Where("id=?", id).Updates(map[string]any{"order_status": OrderStatusCancelled, "cancelled_at": now, "updated_at": now})
	return result.RowsAffected == 1, result.Error
}

func (r *SQLRepository) hasCODCollection(orderID string) (bool, error) {
	var count int64
	err := r.db.Model(&PaymentRecord{}).Where("order_id=? AND kind='payment' AND method=? AND status IN ('verified','completed')", orderID, PaymentMethodCOD).Count(&count).Error
	return count > 0, err
}

func (r *SQLRepository) listReturns(ctx context.Context, orderID string) ([]ReturnRecord, error) {
	var records []ReturnRecord
	err := r.db.WithContext(ctx).Preload("Items").Where("order_id=?", orderID).Order("created_at DESC, id DESC").Find(&records).Error
	return records, err
}
