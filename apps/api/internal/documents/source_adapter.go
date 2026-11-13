package documents

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// SourceReader is the explicit read-only adapter used to snapshot commercial
// facts owned by the orders, catalog, drops, and payments capabilities.
type SourceReader interface {
	loadOrderSource(context.Context, string) (*orderSource, error)
	loadPayment(context.Context, string, string) (*paymentSource, error)
	paymentTotals(context.Context, string) (int, int, error)
	customerOwnsOrder(context.Context, string, string) (bool, error)
}

type postgresSourceReader struct{ db *gorm.DB }

func newSourceReader(db *gorm.DB) SourceReader { return &postgresSourceReader{db: db} }

type orderSource struct {
	OrderNumber, OrderType, PaymentPlan, PrimaryPaymentMethod, RemainingPaymentMethod string
	Subtotal, DeliveryCharge, Discount, CouponDiscount, CouponShippingDiscount        int
	RoundingAdjustment, Total, AdvanceRequired                                        int
	ConfirmedAt                                                                       *time.Time
	DropClosesAt, EstimatedDeliveryStart, EstimatedDeliveryEnd                        *time.Time
	Customer                                                                          CustomerSnapshot
	Lines                                                                             []LineSnapshot
}

func (r *postgresSourceReader) loadOrderSource(ctx context.Context, orderID string) (*orderSource, error) {
	var row struct {
		OrderNumber, CustomerName, CustomerPhoneNormalized, CustomerEmail          string
		BillingName, BillingAddress, DeliveryAddress, District, Area               string
		OrderType, PaymentPlan, PrimaryPaymentMethod, RemainingPaymentMethod       string
		Subtotal, DeliveryCharge, Discount, CouponDiscount, CouponShippingDiscount int
		RoundingAdjustment, Total, AdvanceRequired                                 int
		ConfirmedAt                                                                *time.Time
	}
	err := r.db.WithContext(ctx).Table("orders").Select(`order_number, customer_name, customer_phone_normalized, COALESCE(customer_email,'') AS customer_email,
		COALESCE(billing_name,'') AS billing_name, COALESCE(billing_address,'') AS billing_address, delivery_address, COALESCE(district,'') AS district, COALESCE(area,'') AS area,
		order_type, payment_plan, COALESCE(primary_payment_method,'') AS primary_payment_method, COALESCE(remaining_payment_method,'') AS remaining_payment_method,
		subtotal, delivery_charge, discount, coupon_discount, coupon_shipping_discount, rounding_adjustment, total, advance_required, confirmed_at`).Where("id = ?", orderID).Take(&row).Error
	if err != nil {
		return nil, err
	}
	name := firstNonEmpty(row.BillingName, row.CustomerName)
	billingAddress := firstNonEmpty(row.BillingAddress, row.DeliveryAddress)
	result := &orderSource{OrderNumber: row.OrderNumber, OrderType: row.OrderType, PaymentPlan: row.PaymentPlan, PrimaryPaymentMethod: row.PrimaryPaymentMethod, RemainingPaymentMethod: row.RemainingPaymentMethod, Subtotal: row.Subtotal, DeliveryCharge: row.DeliveryCharge, Discount: row.Discount, CouponDiscount: row.CouponDiscount, CouponShippingDiscount: row.CouponShippingDiscount, RoundingAdjustment: row.RoundingAdjustment, Total: row.Total, AdvanceRequired: row.AdvanceRequired, ConfirmedAt: row.ConfirmedAt, Customer: CustomerSnapshot{Name: name, Phone: row.CustomerPhoneNormalized, Email: row.CustomerEmail, BillingAddress: billingAddress, DeliveryAddress: row.DeliveryAddress, District: row.District, Area: row.Area}}
	if err := r.db.WithContext(ctx).Table("order_items oi").Select("oi.product_name_snapshot AS product_name, oi.variant_label_snapshot AS variant_label, COALESCE(pv.sku,'') AS sku, oi.quantity, oi.unit_price, oi.line_total").Joins("LEFT JOIN product_variants pv ON pv.id = oi.variant_id").Where("oi.order_id = ?", orderID).Order("oi.created_at, oi.id").Scan(&result.Lines).Error; err != nil {
		return nil, err
	}
	if row.OrderType == "preorder" {
		var window struct {
			ClosesAt      *time.Time
			DeliveryStart *time.Time
			DeliveryEnd   *time.Time
		}
		if err := r.db.WithContext(ctx).Table("drops d").Select("d.closes_at, d.estimated_delivery_start AS delivery_start, d.estimated_delivery_end AS delivery_end").Joins("JOIN order_items oi ON oi.drop_id = d.id").Where("oi.order_id = ?", orderID).Limit(1).Scan(&window).Error; err != nil {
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

func (r *postgresSourceReader) loadPayment(ctx context.Context, orderID, paymentID string) (*paymentSource, error) {
	var payment paymentSource
	err := r.db.WithContext(ctx).Table("payments").Select("amount, method, COALESCE(external_reference,'') AS external_reference, COALESCE(reason,'') AS reason").Where("id = ? AND order_id = ? AND status IN ('verified','completed')", paymentID, orderID).Take(&payment).Error
	return &payment, err
}

func (r *postgresSourceReader) paymentTotals(ctx context.Context, orderID string) (paid, refunded int, err error) {
	if err = r.db.WithContext(ctx).Table("payments").Where("order_id = ? AND kind = 'payment' AND status IN ('verified','completed')", orderID).Select("COALESCE(SUM(amount),0)").Scan(&paid).Error; err != nil {
		return
	}
	err = r.db.WithContext(ctx).Table("payments").Where("order_id = ? AND kind = 'refund' AND status = 'completed'", orderID).Select("COALESCE(SUM(amount),0)").Scan(&refunded).Error
	return
}

func (r *postgresSourceReader) customerOwnsOrder(ctx context.Context, orderID, customerID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("orders").Where("id = ? AND customer_id = ?", orderID, customerID).Count(&count).Error
	return count == 1, err
}
