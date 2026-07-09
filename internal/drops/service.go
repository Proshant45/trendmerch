package drops

import (
	"context"
	"regexp"
	"strings"
	"time"
)

type Service interface {
	// Drops
	CreateDrop(ctx context.Context, req CreateDropRequest) (*DropResponse, error)
	GetDrop(ctx context.Context, id string) (*DropDetailResponse, error)
	ListDrops(ctx context.Context, filter DropFilter) ([]DropResponse, error)
	UpdateDrop(ctx context.Context, id string, req UpdateDropRequest) (*DropResponse, error)
	UpdateDropStatus(ctx context.Context, id string, req UpdateDropStatusRequest) (*DropResponse, error)

	// Drop Products
	AddDropProduct(ctx context.Context, dropID string, req AddDropProductRequest) (*DropProductResponse, error)
	ListDropProducts(ctx context.Context, dropID string) ([]DropProductResponse, error)
	UpdateDropProduct(ctx context.Context, id string, req UpdateDropProductRequest) (*DropProductResponse, error)
	RemoveDropProduct(ctx context.Context, id string) error
}

type service struct {
	repo          Repository
	productReader ProductReader
}

func NewService(repo Repository, productReader ProductReader) Service {
	return &service{repo: repo, productReader: productReader}
}

// --- Drops ---

func (s *service) CreateDrop(ctx context.Context, req CreateDropRequest) (*DropResponse, error) {
	code := strings.TrimSpace(req.Code)
	if code == "" {
		generated, err := s.repo.NextDropCode(ctx)
		if err != nil {
			return nil, err
		}
		code = generated
	}

	slug := sanitizeSlug(req.Slug)
	if slug == "" {
		slug = slugify(req.Name)
	}

	paymentRule := strings.ToLower(strings.TrimSpace(req.PaymentRule))
	if paymentRule == "" {
		paymentRule = PaymentRuleAdvanceRequired
	}
	if !IsValidPaymentRule(paymentRule) {
		return nil, ErrInvalidPaymentRule
	}

	if req.AdvanceAmountBDT != nil && *req.AdvanceAmountBDT < 0 {
		return nil, ErrInvalidPrice
	}

	if err := validateDropDates(req.StartsAt, req.ClosesAt, req.EstimatedDeliveryStart, req.EstimatedDeliveryEnd); err != nil {
		return nil, err
	}

	d := &Drop{
		Code:                     code,
		Name:                     strings.TrimSpace(req.Name),
		Slug:                     slug,
		Theme:                    strings.TrimSpace(req.Theme),
		Description:              strings.TrimSpace(req.Description),
		Status:                   DropStatusDraft,
		StartsAt:                 req.StartsAt,
		ClosesAt:                 req.ClosesAt,
		EstimatedProductionStart: req.EstimatedProductionStart,
		EstimatedDeliveryStart:   req.EstimatedDeliveryStart,
		EstimatedDeliveryEnd:     req.EstimatedDeliveryEnd,
		PaymentRule:              paymentRule,
		AdvanceAmountBDT:         req.AdvanceAmountBDT,
		MinimumOrderThreshold:    req.MinimumOrderThreshold,
		SocialPostURL:            strings.TrimSpace(req.SocialPostURL),
	}

	if err := s.repo.CreateDrop(ctx, d); err != nil {
		return nil, err
	}

	resp := ToDropResponse(d)
	return &resp, nil
}

func (s *service) GetDrop(ctx context.Context, id string) (*DropDetailResponse, error) {
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}

	dps, err := s.repo.ListDropProductsByDrop(ctx, d.ID)
	if err != nil {
		return nil, err
	}

	productResps := make([]DropProductResponse, 0, len(dps))
	for i := range dps {
		ps, err := s.productReader.FindProductByID(ctx, dps[i].ProductID)
		if err != nil {
			// Product may have been archived; use placeholder data.
			ps = &ProductSummary{
				ID:   dps[i].ProductID,
				Name: "(deleted product)",
			}
		}
		productResps = append(productResps, ToDropProductResponse(&dps[i], ps))
	}

	resp := ToDropDetailResponse(d, productResps)
	return &resp, nil
}

func (s *service) ListDrops(ctx context.Context, filter DropFilter) ([]DropResponse, error) {
	drops, err := s.repo.ListDrops(ctx, filter)
	if err != nil {
		return nil, err
	}

	resps := make([]DropResponse, len(drops))
	for i := range drops {
		resps[i] = ToDropResponse(&drops[i])
	}
	return resps, nil
}

func (s *service) UpdateDrop(ctx context.Context, id string, req UpdateDropRequest) (*DropResponse, error) {
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !isDropModifiable(d.Status) {
		return nil, ErrDropNotModifiable
	}

	startsAt := d.StartsAt
	if req.StartsAt != nil {
		startsAt = req.StartsAt
	}
	closesAt := d.ClosesAt
	if req.ClosesAt != nil {
		closesAt = req.ClosesAt
	}
	estDelivStart := d.EstimatedDeliveryStart
	if req.EstimatedDeliveryStart != nil {
		estDelivStart = req.EstimatedDeliveryStart
	}
	estDelivEnd := d.EstimatedDeliveryEnd
	if req.EstimatedDeliveryEnd != nil {
		estDelivEnd = req.EstimatedDeliveryEnd
	}

	if err := validateDropDates(startsAt, closesAt, estDelivStart, estDelivEnd); err != nil {
		return nil, err
	}

	if req.Name != nil {
		d.Name = strings.TrimSpace(*req.Name)
	}
	if req.Slug != nil {
		d.Slug = sanitizeSlug(*req.Slug)
	}
	if req.Theme != nil {
		d.Theme = strings.TrimSpace(*req.Theme)
	}
	if req.Description != nil {
		d.Description = strings.TrimSpace(*req.Description)
	}
	if req.StartsAt != nil {
		d.StartsAt = req.StartsAt
	}
	if req.ClosesAt != nil {
		d.ClosesAt = req.ClosesAt
	}
	if req.EstimatedProductionStart != nil {
		d.EstimatedProductionStart = req.EstimatedProductionStart
	}
	if req.EstimatedDeliveryStart != nil {
		d.EstimatedDeliveryStart = req.EstimatedDeliveryStart
	}
	if req.EstimatedDeliveryEnd != nil {
		d.EstimatedDeliveryEnd = req.EstimatedDeliveryEnd
	}
	if req.PaymentRule != nil {
		rule := strings.ToLower(strings.TrimSpace(*req.PaymentRule))
		if !IsValidPaymentRule(rule) {
			return nil, ErrInvalidPaymentRule
		}
		d.PaymentRule = rule
	}
	if req.AdvanceAmountBDT != nil {
		if *req.AdvanceAmountBDT < 0 {
			return nil, ErrInvalidPrice
		}
		d.AdvanceAmountBDT = req.AdvanceAmountBDT
	}
	if req.MinimumOrderThreshold != nil {
		d.MinimumOrderThreshold = req.MinimumOrderThreshold
	}
	if req.SocialPostURL != nil {
		d.SocialPostURL = strings.TrimSpace(*req.SocialPostURL)
	}

	if err := s.repo.UpdateDrop(ctx, d); err != nil {
		return nil, err
	}

	resp := ToDropResponse(d)
	return &resp, nil
}

func (s *service) UpdateDropStatus(ctx context.Context, id string, req UpdateDropStatusRequest) (*DropResponse, error) {
	d, err := s.repo.FindDropByID(ctx, id)
	if err != nil {
		return nil, err
	}

	newStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if !IsValidDropStatus(newStatus) {
		return nil, ErrInvalidDropStatus
	}

	if !CanTransition(d.Status, newStatus) {
		return nil, ErrInvalidStatusTransition
	}

	// Validate transition requirements.
	if newStatus == DropStatusScheduled {
		if d.StartsAt == nil || d.ClosesAt == nil {
			return nil, ErrTransitionRequiresDates
		}
	}
	if newStatus == DropStatusLive {
		if d.ClosesAt == nil {
			return nil, ErrTransitionRequiresDates
		}
	}
	if newStatus == DropStatusClosed {
		count, err := s.repo.CountDropProductsByDrop(ctx, d.ID)
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, ErrTransitionRequiresProducts
		}
	}

	d.Status = newStatus

	if err := s.repo.UpdateDrop(ctx, d); err != nil {
		return nil, err
	}

	resp := ToDropResponse(d)
	return &resp, nil
}

// --- Drop Products ---

func (s *service) AddDropProduct(ctx context.Context, dropID string, req AddDropProductRequest) (*DropProductResponse, error) {
	d, err := s.repo.FindDropByID(ctx, dropID)
	if err != nil {
		return nil, err
	}

	if !canAddRemoveProducts(d.Status) {
		return nil, ErrDropNotModifiable
	}

	ps, err := s.productReader.FindProductByID(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}

	if req.DropPriceBDT != nil && *req.DropPriceBDT < 0 {
		return nil, ErrInvalidPrice
	}

	dp := &DropProduct{
		DropID:       dropID,
		ProductID:    req.ProductID,
		SortOrder:    req.SortOrder,
		Featured:     req.Featured,
		DropPriceBDT: req.DropPriceBDT,
	}

	if err := s.repo.CreateDropProduct(ctx, dp); err != nil {
		return nil, err
	}

	resp := ToDropProductResponse(dp, ps)
	return &resp, nil
}

func (s *service) ListDropProducts(ctx context.Context, dropID string) ([]DropProductResponse, error) {
	if _, err := s.repo.FindDropByID(ctx, dropID); err != nil {
		return nil, err
	}

	dps, err := s.repo.ListDropProductsByDrop(ctx, dropID)
	if err != nil {
		return nil, err
	}

	resps := make([]DropProductResponse, 0, len(dps))
	for i := range dps {
		ps, err := s.productReader.FindProductByID(ctx, dps[i].ProductID)
		if err != nil {
			ps = &ProductSummary{
				ID:   dps[i].ProductID,
				Name: "(deleted product)",
			}
		}
		resps = append(resps, ToDropProductResponse(&dps[i], ps))
	}
	return resps, nil
}

func (s *service) UpdateDropProduct(ctx context.Context, id string, req UpdateDropProductRequest) (*DropProductResponse, error) {
	dp, err := s.repo.FindDropProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	d, err := s.repo.FindDropByID(ctx, dp.DropID)
	if err != nil {
		return nil, err
	}

	if !canEditDropProduct(d.Status) {
		return nil, ErrDropProductNotModifiable
	}

	if req.SortOrder != nil {
		dp.SortOrder = *req.SortOrder
	}
	if req.Featured != nil {
		dp.Featured = *req.Featured
	}
	if req.DropPriceBDT != nil {
		if *req.DropPriceBDT < 0 {
			return nil, ErrInvalidPrice
		}
		dp.DropPriceBDT = req.DropPriceBDT
	}

	if err := s.repo.UpdateDropProduct(ctx, dp); err != nil {
		return nil, err
	}

	ps, err := s.productReader.FindProductByID(ctx, dp.ProductID)
	if err != nil {
		ps = &ProductSummary{
			ID:   dp.ProductID,
			Name: "(deleted product)",
		}
	}

	resp := ToDropProductResponse(dp, ps)
	return &resp, nil
}

func (s *service) RemoveDropProduct(ctx context.Context, id string) error {
	dp, err := s.repo.FindDropProductByID(ctx, id)
	if err != nil {
		return err
	}

	d, err := s.repo.FindDropByID(ctx, dp.DropID)
	if err != nil {
		return err
	}

	if !canAddRemoveProducts(d.Status) {
		return ErrDropNotModifiable
	}

	return s.repo.DeleteDropProduct(ctx, id)
}

// --- Helper Functions ---

func slugify(s string) string {
	s = strings.ToLower(s)
	reg := regexp.MustCompile("[^a-z0-9]+")
	s = reg.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

func sanitizeSlug(s string) string {
	return slugify(s)
}

func validateDropDates(startsAt, closesAt *time.Time, estDelivStart, estDelivEnd *time.Time) error {
	if startsAt != nil && closesAt != nil {
		if !closesAt.After(*startsAt) {
			return ErrClosesAtBeforeStartsAt
		}
	}
	if estDelivStart != nil && estDelivEnd != nil {
		if estDelivEnd.Before(*estDelivStart) {
			return ErrEstimatedDeliveryEndBeforeStart
		}
	}
	return nil
}
