package orders

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CouponCreateRequest struct {
	Code                   string     `json:"code"`
	DiscountType           string     `json:"discount_type"`
	Value                  int        `json:"value"`
	MaxDiscount            *int       `json:"max_discount"`
	MinimumSubtotal        int        `json:"minimum_subtotal"`
	StartsAt               *time.Time `json:"starts_at"`
	EndsAt                 *time.Time `json:"ends_at"`
	UsageLimit             *int       `json:"usage_limit"`
	PerCustomerLimit       *int       `json:"per_customer_limit"`
	Active                 bool       `json:"active"`
	EligibleOrderTypes     []string   `json:"eligible_order_types"`
	DropIDs                []string   `json:"drop_ids"`
	ProductIDs             []string   `json:"product_ids"`
	ReducesRequiredAdvance bool       `json:"reduces_required_advance"`
}

type CouponAdminService interface {
	Create(context.Context, CouponCreateRequest) (*Coupon, error)
	List(context.Context, bool) ([]Coupon, error)
	Update(context.Context, string, CouponCreateRequest) (*Coupon, error)
}

type couponAdminService struct{ db *gorm.DB }

func NewCouponAdminService(db *gorm.DB) CouponAdminService { return &couponAdminService{db: db} }

func (s *couponAdminService) Create(ctx context.Context, req CouponCreateRequest) (*Coupon, error) {
	coupon, err := normalizeCoupon(req)
	if err != nil {
		return nil, err
	}
	coupon.ID = uuid.NewString()
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(coupon).Error; err != nil {
			return err
		}
		return saveCouponConfiguration(tx, coupon.ID, req)
	}); err != nil {
		return nil, err
	}
	return coupon, nil
}

func (s *couponAdminService) List(ctx context.Context, includeInactive bool) ([]Coupon, error) {
	var coupons []Coupon
	query := s.db.WithContext(ctx).Order("created_at DESC")
	if !includeInactive {
		query = query.Where("active = ?", true)
	}
	if err := query.Find(&coupons).Error; err != nil {
		return nil, err
	}
	for i := range coupons {
		if err := s.loadConfiguration(ctx, &coupons[i]); err != nil {
			return nil, err
		}
	}
	return coupons, nil
}

func (s *couponAdminService) Update(ctx context.Context, id string, req CouponCreateRequest) (*Coupon, error) {
	var coupon Coupon
	if err := s.db.WithContext(ctx).First(&coupon, "id = ?", id).Error; err != nil {
		return nil, err
	}
	updated, err := normalizeCoupon(req)
	if err != nil {
		return nil, err
	}
	updated.ID = coupon.ID
	updated.CreatedAt = coupon.CreatedAt
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(updated).Error; err != nil {
			return err
		}
		return saveCouponConfiguration(tx, updated.ID, req)
	}); err != nil {
		return nil, err
	}
	return updated, nil
}

func normalizeCoupon(req CouponCreateRequest) (*Coupon, error) {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" || req.MinimumSubtotal < 0 || req.Value < 0 {
		return nil, ErrCouponNotEligible
	}
	if req.DiscountType != CouponTypePercentage && req.DiscountType != CouponTypeFixed && req.DiscountType != CouponTypeFreeShipping {
		return nil, ErrCouponNotEligible
	}
	if req.DiscountType == CouponTypePercentage && (req.Value < 1 || req.Value > 100) {
		return nil, ErrCouponNotEligible
	}
	if req.DiscountType == CouponTypeFixed && req.Value <= 0 {
		return nil, ErrCouponNotEligible
	}
	if req.DiscountType == CouponTypeFreeShipping && req.Value != 0 {
		return nil, ErrCouponNotEligible
	}
	if req.EndsAt != nil && req.StartsAt != nil && !req.EndsAt.After(*req.StartsAt) {
		return nil, ErrCouponNotEligible
	}
	if req.MaxDiscount != nil && (*req.MaxDiscount < 0 || req.DiscountType != CouponTypePercentage) {
		return nil, ErrCouponNotEligible
	}
	if req.UsageLimit != nil && *req.UsageLimit <= 0 {
		return nil, ErrCouponNotEligible
	}
	if req.PerCustomerLimit != nil && *req.PerCustomerLimit <= 0 {
		return nil, ErrCouponNotEligible
	}
	orderTypes := req.EligibleOrderTypes
	if len(orderTypes) == 0 {
		orderTypes = []string{OrderTypeReadyStock}
	}
	for _, orderType := range orderTypes {
		if orderType != OrderTypeReadyStock && orderType != OrderTypePreorder {
			return nil, ErrCouponNotEligible
		}
	}
	return &Coupon{Code: code, DiscountType: req.DiscountType, Value: req.Value, MaxDiscount: req.MaxDiscount, MinimumSubtotal: req.MinimumSubtotal, StartsAt: req.StartsAt, EndsAt: req.EndsAt, UsageLimit: req.UsageLimit, PerCustomerLimit: req.PerCustomerLimit, Active: req.Active, ReducesRequiredAdvance: req.ReducesRequiredAdvance, EligibleOrderTypes: orderTypes, DropIDs: req.DropIDs, ProductIDs: req.ProductIDs}, nil
}

func saveCouponConfiguration(tx *gorm.DB, couponID string, req CouponCreateRequest) error {
	orderTypes := req.EligibleOrderTypes
	if len(orderTypes) == 0 {
		orderTypes = []string{OrderTypeReadyStock}
	}
	if err := tx.Exec(`UPDATE coupons SET eligible_order_types=string_to_array(?,','),reduces_required_advance=? WHERE id=?`, strings.Join(orderTypes, ","), req.ReducesRequiredAdvance, couponID).Error; err != nil {
		return err
	}
	if err := tx.Exec(`DELETE FROM coupon_drop_scopes WHERE coupon_id=?`, couponID).Error; err != nil {
		return err
	}
	if err := tx.Exec(`DELETE FROM coupon_product_scopes WHERE coupon_id=?`, couponID).Error; err != nil {
		return err
	}
	for _, id := range req.DropIDs {
		if err := tx.Exec(`INSERT INTO coupon_drop_scopes(coupon_id,drop_id) VALUES(?,?)`, couponID, id).Error; err != nil {
			return err
		}
	}
	for _, id := range req.ProductIDs {
		if err := tx.Exec(`INSERT INTO coupon_product_scopes(coupon_id,product_id) VALUES(?,?)`, couponID, id).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *couponAdminService) loadConfiguration(ctx context.Context, coupon *Coupon) error {
	var csv string
	if err := s.db.WithContext(ctx).Raw(`SELECT array_to_string(eligible_order_types,',') FROM coupons WHERE id=?`, coupon.ID).Scan(&csv).Error; err != nil {
		return err
	}
	if csv != "" {
		coupon.EligibleOrderTypes = strings.Split(csv, ",")
	}
	if err := s.db.WithContext(ctx).Table("coupon_drop_scopes").Where("coupon_id=?", coupon.ID).Pluck("drop_id", &coupon.DropIDs).Error; err != nil {
		return err
	}
	return s.db.WithContext(ctx).Table("coupon_product_scopes").Where("coupon_id=?", coupon.ID).Pluck("product_id", &coupon.ProductIDs).Error
}
