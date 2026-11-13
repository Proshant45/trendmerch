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

func TestValidPaymentRejectionReason(t *testing.T) {
	valid := []string{
		PaymentRejectionReasonWrongAmount,
		PaymentRejectionReasonTransactionNotFound,
		PaymentRejectionReasonSenderPhoneMismatch,
		PaymentRejectionReasonDuplicatePayment,
		PaymentRejectionReasonSuspectedFraud,
		PaymentRejectionReasonExpiredWindow,
		PaymentRejectionReasonOther,
	}
	for _, reason := range valid {
		if !ValidPaymentRejectionReason(reason) {
			t.Fatalf("expected %q to be a valid rejection reason", reason)
		}
	}

	invalid := []string{"", "wrong amount", "WRONG_AMOUNT", "fraud", "random-note", "did_not_send"}
	for _, reason := range invalid {
		if ValidPaymentRejectionReason(reason) {
			t.Fatalf("expected %q to be an invalid rejection reason", reason)
		}
	}
}

func TestToPaymentAttemptResponsePersistsRejectionFields(t *testing.T) {
	reason := PaymentRejectionReasonWrongAmount
	note := "customer sent 400 instead of 500"
	attempt := &PaymentAttempt{
		ID: "att-1", OrderID: "order-1", Method: PaymentMethodManualBKash, Amount: 40000,
		Status: PaymentAttemptRejected, RejectionReason: &reason,
		RejectionNote: &note,
	}
	response := toPaymentAttemptResponse(attempt)
	if response.RejectionReason != PaymentRejectionReasonWrongAmount {
		t.Fatalf("expected rejection_reason %q, got %q", PaymentRejectionReasonWrongAmount, response.RejectionReason)
	}
	if response.RejectionNote != note {
		t.Fatalf("expected rejection_note %q, got %q", note, response.RejectionNote)
	}
}
