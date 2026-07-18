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
	GetCurrentPublicDrop(ctx context.Context) (*PublicDropResponse, error)
	GetPublicDropBySlug(ctx context.Context, slug string) (*PublicDropResponse, error)
	ListDrops(ctx context.Context, filter DropFilter) ([]DropResponse, error)
	UpdateDrop(ctx context.Context, id string, req UpdateDropRequest) (*DropResponse, error)
	UpdateDropStatus(ctx context.Context, id string, req UpdateDropStatusRequest) (*DropResponse, error)

	// Drop Products
	AddDropProduct(ctx context.Context, dropID string, req AddDropProductRequest) (*DropProductResponse, error)
	ListDropProducts(ctx context.Context, dropID string) ([]DropProductResponse, error)
	UpdateDropProduct(ctx context.Context, id string, req UpdateDropProductRequest) (*DropProductResponse, error)
	RemoveDropProduct(ctx context.Context, id string) error
	AddDropVariant(ctx context.Context, dropProductID string, req AddDropVariantRequest) (*DropVariantResponse, error)
	ListDropVariants(ctx context.Context, dropProductID string) ([]DropVariantResponse, error)
	UpdateDropVariant(ctx context.Context, id string, req UpdateDropVariantRequest) (*DropVariantResponse, error)
	RemoveDropVariant(ctx context.Context, id string) error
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

	if req.AdvanceAmount != nil && *req.AdvanceAmount < 0 {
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
		AdvanceAmount:            req.AdvanceAmount,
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
		resp, err := s.dropProductResponse(ctx, &dps[i], ps)
		if err != nil {
			return nil, err
		}
		productResps = append(productResps, resp)
	}

	resp := ToDropDetailResponse(d, productResps)
	return &resp, nil
}

func (s *service) GetCurrentPublicDrop(ctx context.Context) (*PublicDropResponse, error) {
	drops, err := s.repo.ListDrops(ctx, DropFilter{})
	if err != nil {
		return nil, err
	}

	// Prefer campaigns that can currently accept orders, then upcoming drops,
	// then the active post-close campaign customers may still be tracking.
	priority := []string{
		DropStatusLive,
		DropStatusScheduled,
		DropStatusClosed,
		DropStatusProductionPending,
		DropStatusInProduction,
		DropStatusProductionComplete,
	}
	for _, status := range priority {
		for i := range drops {
			if drops[i].Status == status {
				detail, err := s.GetDrop(ctx, drops[i].ID)
				if err != nil {
					return nil, err
				}
				resp := ToPublicDropResponse(detail)
				return &resp, nil
			}
		}
	}

	return nil, ErrDropNotFound
}

func (s *service) GetPublicDropBySlug(ctx context.Context, slug string) (*PublicDropResponse, error) {
	drops, err := s.repo.ListDrops(ctx, DropFilter{Search: strings.TrimSpace(slug)})
	if err != nil {
		return nil, err
	}
	for i := range drops {
		if drops[i].Slug != strings.TrimSpace(slug) {
			continue
		}
		switch drops[i].Status {
		case DropStatusLive, DropStatusClosed, DropStatusProductionPending,
			DropStatusInProduction, DropStatusProductionComplete, DropStatusArchived:
		default:
			return nil, ErrDropNotFound
		}
		detail, err := s.GetDrop(ctx, drops[i].ID)
		if err != nil {
			return nil, err
		}
		response := ToPublicDropResponse(detail)
		return &response, nil
	}
	return nil, ErrDropNotFound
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
	if req.AdvanceAmount != nil {
		if *req.AdvanceAmount < 0 {
			return nil, ErrInvalidPrice
		}
		d.AdvanceAmount = req.AdvanceAmount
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

	// Scheduling and opening both commit a customer-facing preorder offer.
	if newStatus == DropStatusScheduled || newStatus == DropStatusLive {
		if err := s.validateReadiness(ctx, d); err != nil {
			return nil, err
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

	if req.DropPrice != nil && *req.DropPrice < 0 {
		return nil, ErrInvalidPrice
	}
	if req.ProductionMinimum != nil && *req.ProductionMinimum <= 0 {
		return nil, ErrTransitionRequiresProductionMinimum
	}

	dp := &DropProduct{
		DropID:            dropID,
		ProductID:         req.ProductID,
		SortOrder:         req.SortOrder,
		Featured:          req.Featured,
		DropPrice:         req.DropPrice,
		ProductionMinimum: req.ProductionMinimum,
	}

	if err := s.repo.CreateDropProduct(ctx, dp); err != nil {
		return nil, err
	}

	resp := ToDropProductResponse(dp, ps, []DropVariantResponse{})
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
		resp, err := s.dropProductResponse(ctx, &dps[i], ps)
		if err != nil {
			return nil, err
		}
		resps = append(resps, resp)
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
	if req.DropPrice != nil {
		if *req.DropPrice < 0 {
			return nil, ErrInvalidPrice
		}
		dp.DropPrice = req.DropPrice
	}
	if req.ProductionMinimum != nil {
		if *req.ProductionMinimum <= 0 {
			return nil, ErrTransitionRequiresProductionMinimum
		}
		dp.ProductionMinimum = req.ProductionMinimum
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

	resp, err := s.dropProductResponse(ctx, dp, ps)
	if err != nil {
		return nil, err
	}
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

// --- Drop Variants ---

func (s *service) AddDropVariant(ctx context.Context, dropProductID string, req AddDropVariantRequest) (*DropVariantResponse, error) {
	dp, err := s.repo.FindDropProductByID(ctx, dropProductID)
	if err != nil {
		return nil, err
	}
	d, err := s.repo.FindDropByID(ctx, dp.DropID)
	if err != nil {
		return nil, err
	}
	if !canAddRemoveProducts(d.Status) {
		return nil, ErrDropNotModifiable
	}
	vs, err := s.productReader.FindVariantByID(ctx, req.VariantID)
	if err != nil {
		return nil, err
	}
	if vs.ProductID != dp.ProductID {
		return nil, ErrVariantNotInProduct
	}
	if !vs.Active {
		return nil, ErrVariantNotActive
	}
	if err := validateVariantTerms(req.PreorderPrice, req.RequiredAdvance); err != nil {
		return nil, err
	}
	dv := &DropVariant{DropProductID: dp.ID, VariantID: vs.ID, PreorderPrice: req.PreorderPrice, RequiredAdvance: req.RequiredAdvance}
	if err := s.repo.CreateDropVariant(ctx, dv); err != nil {
		return nil, err
	}
	resp := ToDropVariantResponse(dv, vs)
	return &resp, nil
}

func (s *service) ListDropVariants(ctx context.Context, dropProductID string) ([]DropVariantResponse, error) {
	if _, err := s.repo.FindDropProductByID(ctx, dropProductID); err != nil {
		return nil, err
	}
	variants, err := s.repo.ListDropVariantsByDropProduct(ctx, dropProductID)
	if err != nil {
		return nil, err
	}
	return s.dropVariantResponses(ctx, variants)
}

func (s *service) UpdateDropVariant(ctx context.Context, id string, req UpdateDropVariantRequest) (*DropVariantResponse, error) {
	dv, err := s.repo.FindDropVariantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dp, err := s.repo.FindDropProductByID(ctx, dv.DropProductID)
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
	price, advance := dv.PreorderPrice, dv.RequiredAdvance
	if req.PreorderPrice != nil {
		price = *req.PreorderPrice
	}
	if req.RequiredAdvance != nil {
		advance = *req.RequiredAdvance
	}
	if err := validateVariantTerms(price, advance); err != nil {
		return nil, err
	}
	dv.PreorderPrice, dv.RequiredAdvance = price, advance
	if err := s.repo.UpdateDropVariant(ctx, dv); err != nil {
		return nil, err
	}
	vs, err := s.productReader.FindVariantByID(ctx, dv.VariantID)
	if err != nil {
		return nil, err
	}
	resp := ToDropVariantResponse(dv, vs)
	return &resp, nil
}

func (s *service) RemoveDropVariant(ctx context.Context, id string) error {
	dv, err := s.repo.FindDropVariantByID(ctx, id)
	if err != nil {
		return err
	}
	dp, err := s.repo.FindDropProductByID(ctx, dv.DropProductID)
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
	return s.repo.DeleteDropVariant(ctx, id)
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

func validateVariantTerms(price, advance int) error {
	if price < 0 {
		return ErrInvalidPrice
	}
	if advance < 0 || advance > price {
		return ErrInvalidRequiredAdvance
	}
	return nil
}

func (s *service) dropProductResponse(ctx context.Context, dp *DropProduct, ps *ProductSummary) (DropProductResponse, error) {
	variants, err := s.repo.ListDropVariantsByDropProduct(ctx, dp.ID)
	if err != nil {
		return DropProductResponse{}, err
	}
	variantResponses, err := s.dropVariantResponses(ctx, variants)
	if err != nil {
		return DropProductResponse{}, err
	}
	return ToDropProductResponse(dp, ps, variantResponses), nil
}

func (s *service) dropVariantResponses(ctx context.Context, variants []DropVariant) ([]DropVariantResponse, error) {
	responses := make([]DropVariantResponse, 0, len(variants))
	for i := range variants {
		vs, err := s.productReader.FindVariantByID(ctx, variants[i].VariantID)
		if err != nil {
			return nil, err
		}
		responses = append(responses, ToDropVariantResponse(&variants[i], vs))
	}
	return responses, nil
}

func (s *service) validateReadiness(ctx context.Context, d *Drop) error {
	if d.StartsAt == nil || d.ClosesAt == nil {
		return ErrTransitionRequiresDates
	}
	if d.EstimatedDeliveryStart == nil || d.EstimatedDeliveryEnd == nil {
		return ErrTransitionRequiresDeliveryWindow
	}
	if err := validateDropDates(d.StartsAt, d.ClosesAt, d.EstimatedDeliveryStart, d.EstimatedDeliveryEnd); err != nil {
		return err
	}
	products, err := s.repo.ListDropProductsByDrop(ctx, d.ID)
	if err != nil {
		return err
	}
	if len(products) == 0 {
		return ErrTransitionRequiresProducts
	}
	for i := range products {
		dp := &products[i]
		if dp.ProductionMinimum == nil || *dp.ProductionMinimum <= 0 {
			return ErrTransitionRequiresProductionMinimum
		}
		product, err := s.productReader.FindProductByID(ctx, dp.ProductID)
		if err != nil {
			return err
		}
		if product.Status != "active" {
			return ErrProductNotStorefrontReady
		}
		overlaps, err := s.repo.HasOverlappingProductWindow(ctx, dp.ProductID, d.ID, *d.StartsAt, *d.ClosesAt)
		if err != nil {
			return err
		}
		if overlaps {
			return ErrOverlappingDropWindow
		}
		variants, err := s.repo.ListDropVariantsByDropProduct(ctx, dp.ID)
		if err != nil {
			return err
		}
		if len(variants) == 0 {
			return ErrTransitionRequiresVariants
		}
		for j := range variants {
			vs, err := s.productReader.FindVariantByID(ctx, variants[j].VariantID)
			if err != nil {
				return err
			}
			if vs.ProductID != dp.ProductID {
				return ErrVariantNotInProduct
			}
			if !vs.Active {
				return ErrVariantNotActive
			}
			if err := validateVariantTerms(variants[j].PreorderPrice, variants[j].RequiredAdvance); err != nil {
				return err
			}
			if d.PaymentRule == PaymentRuleFullPayment && variants[j].RequiredAdvance != variants[j].PreorderPrice {
				return ErrInvalidRequiredAdvance
			}
		}
	}
	return nil
}
