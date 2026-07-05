package catalog

import (
	"context"
	"regexp"
	"strings"
)

type Service interface {
	// Categories
	CreateCategory(ctx context.Context, req CreateCategoryRequest) (*CategoryResponse, error)
	GetCategory(ctx context.Context, id string) (*CategoryResponse, error)
	ListCategories(ctx context.Context) ([]CategoryResponse, error)
	UpdateCategory(ctx context.Context, id string, req UpdateCategoryRequest) (*CategoryResponse, error)
	DeleteCategory(ctx context.Context, id string) error

	// Products
	CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error)
	GetProduct(ctx context.Context, id string) (*ProductResponse, error)
	ListProducts(ctx context.Context, filter ProductFilter) ([]ProductResponse, error)
	UpdateProduct(ctx context.Context, id string, req UpdateProductRequest) (*ProductResponse, error)
	DeleteProduct(ctx context.Context, id string) error

	// Variants
	CreateVariant(ctx context.Context, productID string, req CreateVariantRequest) (*VariantResponse, error)
	ListVariants(ctx context.Context, productID string) ([]VariantResponse, error)
	UpdateVariant(ctx context.Context, id string, req UpdateVariantRequest) (*VariantResponse, error)
	DeleteVariant(ctx context.Context, id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// --- Categories ---

func (s *service) CreateCategory(ctx context.Context, req CreateCategoryRequest) (*CategoryResponse, error) {
	slug := sanitizeSlug(req.Slug)
	if slug == "" {
		slug = slugify(req.Name)
	}

	cat := &Category{
		Name:        strings.TrimSpace(req.Name),
		Slug:        slug,
		Description: strings.TrimSpace(req.Description),
		SortOrder:   req.SortOrder,
		Status:      CategoryStatusActive,
	}

	if err := s.repo.CreateCategory(ctx, cat); err != nil {
		return nil, err
	}

	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *service) GetCategory(ctx context.Context, id string) (*CategoryResponse, error) {
	cat, err := s.repo.FindCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *service) ListCategories(ctx context.Context) ([]CategoryResponse, error) {
	categories, err := s.repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}

	resps := make([]CategoryResponse, len(categories))
	for i := range categories {
		resps[i] = ToCategoryResponse(&categories[i])
	}
	return resps, nil
}

func (s *service) UpdateCategory(ctx context.Context, id string, req UpdateCategoryRequest) (*CategoryResponse, error) {
	cat, err := s.repo.FindCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		cat.Name = strings.TrimSpace(*req.Name)
	}
	if req.Slug != nil {
		cat.Slug = sanitizeSlug(*req.Slug)
	}
	if req.Description != nil {
		cat.Description = strings.TrimSpace(*req.Description)
	}
	if req.SortOrder != nil {
		cat.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*req.Status))
		if status != CategoryStatusActive && status != CategoryStatusInactive {
			return nil, ErrInvalidStatus
		}
		cat.Status = status
	}

	if err := s.repo.UpdateCategory(ctx, cat); err != nil {
		return nil, err
	}

	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *service) DeleteCategory(ctx context.Context, id string) error {
	return s.repo.DeleteCategory(ctx, id)
}

// --- Products ---

func (s *service) CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error) {
	// Validate category exists
	_, err := s.repo.FindCategoryByID(ctx, req.CategoryID)
	if err != nil {
		return nil, err
	}

	if req.BasePrice == nil || *req.BasePrice < 0 {
		return nil, ErrInvalidPrice
	}

	slug := sanitizeSlug(req.Slug)
	if slug == "" {
		slug = slugify(req.Name)
	}

	p := &Product{
		CategoryID:  req.CategoryID,
		Name:        strings.TrimSpace(req.Name),
		Slug:        slug,
		Description: strings.TrimSpace(req.Description),
		BasePrice:   *req.BasePrice,
		Status:      ProductStatusDraft,
	}

	if err := s.repo.CreateProduct(ctx, p); err != nil {
		return nil, err
	}

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *service) GetProduct(ctx context.Context, id string) (*ProductResponse, error) {
	p, err := s.repo.FindProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *service) ListProducts(ctx context.Context, filter ProductFilter) ([]ProductResponse, error) {
	products, err := s.repo.ListProducts(ctx, filter)
	if err != nil {
		return nil, err
	}

	resps := make([]ProductResponse, len(products))
	for i := range products {
		resps[i] = ToProductResponse(&products[i])
	}
	return resps, nil
}

func (s *service) UpdateProduct(ctx context.Context, id string, req UpdateProductRequest) (*ProductResponse, error) {
	p, err := s.repo.FindProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.CategoryID != nil {
		// Validate category exists
		_, err := s.repo.FindCategoryByID(ctx, *req.CategoryID)
		if err != nil {
			return nil, err
		}
		p.CategoryID = *req.CategoryID
	}
	if req.Name != nil {
		p.Name = strings.TrimSpace(*req.Name)
	}
	if req.Slug != nil {
		p.Slug = sanitizeSlug(*req.Slug)
	}
	if req.Description != nil {
		p.Description = strings.TrimSpace(*req.Description)
	}
	if req.BasePrice != nil {
		if *req.BasePrice < 0 {
			return nil, ErrInvalidPrice
		}
		p.BasePrice = *req.BasePrice
	}
	if req.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*req.Status))
		if status != ProductStatusDraft && status != ProductStatusActive && status != ProductStatusPaused && status != ProductStatusArchived {
			return nil, ErrInvalidStatus
		}
		p.Status = status
	}

	if err := s.repo.UpdateProduct(ctx, p); err != nil {
		return nil, err
	}

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *service) DeleteProduct(ctx context.Context, id string) error {
	return s.repo.DeleteProduct(ctx, id)
}

// --- Variants ---

func (s *service) CreateVariant(ctx context.Context, productID string, req CreateVariantRequest) (*VariantResponse, error) {
	p, err := s.repo.FindProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	tshirtType := strings.ToLower(strings.TrimSpace(req.TShirtType))
	if tshirtType == "" {
		tshirtType = TShirtTypeRegular
	}
	if tshirtType != TShirtTypeRegular && tshirtType != TShirtTypeOversized && tshirtType != TShirtTypeDropShoulder {
		return nil, ErrInvalidTShirtType
	}

	var priceOverride *int
	if req.PriceOverride.Set && req.PriceOverride.Valid {
		if req.PriceOverride.Value < 0 {
			return nil, ErrInvalidPrice
		}
		po := req.PriceOverride.Value
		priceOverride = &po
	}

	if req.StockQuantity < 0 {
		req.StockQuantity = 0
	}

	v := &ProductVariant{
		ProductID:     productID,
		Size:          strings.ToUpper(strings.TrimSpace(req.Size)),
		ColorName:     strings.TrimSpace(req.ColorName),
		ColorHex:      strings.TrimSpace(req.ColorHex),
		TShirtType:    tshirtType,
		PriceOverride: priceOverride,
		StockQuantity: req.StockQuantity,
		Active:        true,
	}

	if err := s.repo.CreateVariant(ctx, v); err != nil {
		return nil, err
	}

	resp := ToVariantResponse(v, p.BasePrice)
	return &resp, nil
}

func (s *service) ListVariants(ctx context.Context, productID string) ([]VariantResponse, error) {
	p, err := s.repo.FindProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	variants, err := s.repo.ListVariantsByProduct(ctx, productID)
	if err != nil {
		return nil, err
	}

	resps := make([]VariantResponse, len(variants))
	for i := range variants {
		resps[i] = ToVariantResponse(&variants[i], p.BasePrice)
	}
	return resps, nil
}

func (s *service) UpdateVariant(ctx context.Context, id string, req UpdateVariantRequest) (*VariantResponse, error) {
	v, err := s.repo.FindVariantByID(ctx, id)
	if err != nil {
		return nil, err
	}

	p, err := s.repo.FindProductByID(ctx, v.ProductID)
	if err != nil {
		return nil, err
	}

	if req.Size != nil {
		v.Size = strings.ToUpper(strings.TrimSpace(*req.Size))
	}
	if req.ColorName != nil {
		v.ColorName = strings.TrimSpace(*req.ColorName)
	}
	if req.ColorHex != nil {
		v.ColorHex = strings.TrimSpace(*req.ColorHex)
	}
	if req.TShirtType != nil {
		tshirtType := strings.ToLower(strings.TrimSpace(*req.TShirtType))
		if tshirtType != TShirtTypeRegular && tshirtType != TShirtTypeOversized && tshirtType != TShirtTypeDropShoulder {
			return nil, ErrInvalidTShirtType
		}
		v.TShirtType = tshirtType
	}
	if req.PriceOverride.Set {
		if !req.PriceOverride.Valid {
			v.PriceOverride = nil
		} else {
			if req.PriceOverride.Value < 0 {
				return nil, ErrInvalidPrice
			}
			po := req.PriceOverride.Value
			v.PriceOverride = &po
		}
	}
	if req.StockQuantity != nil {
		qty := *req.StockQuantity
		if qty < 0 {
			qty = 0
		}
		v.StockQuantity = qty
	}
	if req.Active != nil {
		v.Active = *req.Active
	}

	if err := s.repo.UpdateVariant(ctx, v); err != nil {
		return nil, err
	}

	resp := ToVariantResponse(v, p.BasePrice)
	return &resp, nil
}

func (s *service) DeleteVariant(ctx context.Context, id string) error {
	return s.repo.DeleteVariant(ctx, id)
}

// --- Helper Functions ---

func slugify(s string) string {
	s = strings.ToLower(s)
	// Replace non-alphanumeric with dashes
	reg := regexp.MustCompile("[^a-z0-9]+")
	s = reg.ReplaceAllString(s, "-")
	// Trim trailing/leading dashes
	s = strings.Trim(s, "-")
	return s
}

func sanitizeSlug(s string) string {
	return slugify(s)
}
