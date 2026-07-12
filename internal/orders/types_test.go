package orders

import "testing"

func TestReadyStockCheckoutConfirmationIncludesAuthoritativePricing(t *testing.T) {
	couponID := "coupon-1"
	order := &Order{
		ID: "order-1", OrderNumber: "TM-1", Subtotal: 10000, DeliveryCharge: 8000,
		Discount: 2000, CouponID: &couponID, CouponCode: "SPRING20", CouponType: CouponTypePercentage,
		CouponDiscount: 2000, CouponShippingDiscount: 0, Total: 16000, AmountDue: 16000,
		OrderStatus: OrderStatusPendingConfirmation, PaymentStatus: PaymentStatusUnpaid,
		DeliveryStatus: DeliveryStatusNotReady,
	}
	response := ToReadyStockCheckoutConfirmationResponse(order)
	if response.OrderID != order.ID || response.Subtotal != order.Subtotal || response.Discount != order.Discount || response.CouponCode != order.CouponCode {
		t.Fatalf("pricing snapshot was not copied: %+v", response)
	}
}
