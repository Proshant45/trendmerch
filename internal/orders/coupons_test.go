package orders

import "testing"

func TestNormalizeCouponValidatesLimitsAndDiscountCaps(t *testing.T) {
	maxDiscount := 2500
	coupon, err := normalizeCoupon(CouponCreateRequest{
		Code: " spring20 ", DiscountType: CouponTypePercentage, Value: 20,
		MaxDiscount: &maxDiscount, UsageLimit: couponIntPtr(10), PerCustomerLimit: couponIntPtr(1), Active: true,
	})
	if err != nil {
		t.Fatalf("normalize coupon: %v", err)
	}
	if coupon.Code != "SPRING20" || coupon.MaxDiscount == nil || *coupon.MaxDiscount != maxDiscount {
		t.Fatalf("unexpected normalized coupon: %+v", coupon)
	}

	if _, err := normalizeCoupon(CouponCreateRequest{Code: "FIXED", DiscountType: CouponTypeFixed, Value: 100, MaxDiscount: &maxDiscount}); err != ErrCouponNotEligible {
		t.Fatalf("expected fixed coupon max cap to be rejected, got %v", err)
	}
	if _, err := normalizeCoupon(CouponCreateRequest{Code: "LIMIT", DiscountType: CouponTypeFixed, Value: 100, UsageLimit: couponIntPtr(0)}); err != ErrCouponNotEligible {
		t.Fatalf("expected non-positive usage limit to be rejected, got %v", err)
	}
}

func couponIntPtr(value int) *int { return &value }
