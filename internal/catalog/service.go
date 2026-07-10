package catalog

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

type Service interface {
	// Categories
	CreateCategory(ctx context.Context, req CreateCategoryRequest) (*CategoryResponse, error)
	GetCategory(ctx context.Context, id string) (*CategoryResponse, error)
	ListCategories(ctx context.Context) ([]CategoryResponse, error)
	ListPublicCategories(ctx context.Context) ([]CategoryResponse, error)
	UpdateCategory(ctx context.Context, id string, req UpdateCategoryRequest) (*CategoryResponse, error)
	DeleteCategory(ctx context.Context, id string) error

	// Products
	CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error)
	GetProduct(ctx context.Context, id string) (*ProductResponse, error)
	ListProducts(ctx context.Context, filter ProductFilter) ([]ProductResponse, error)
	UpdateProduct(ctx context.Context, id string, req UpdateProductRequest) (*ProductResponse, error)
	DeleteProduct(ctx context.Context, id string) error

	// Public Products
	ListPublicProducts(ctx context.Context, filter PublicProductFilter) (*PublicProductListResponse, error)
	GetPublicProductBySlug(ctx context.Context, slug string) (*PublicProductResponse, error)

	// Variants
	CreateVariant(ctx context.Context, productID string, req CreateVariantRequest) (*VariantResponse, error)
	ListVariants(ctx context.Context, productID string) ([]VariantResponse, error)
	UpdateVariant(ctx context.Context, id string, req UpdateVariantRequest) (*VariantResponse, error)
	DeleteVariant(ctx context.Context, id string) error

	// Product Images
	CreateImageUploadURL(ctx context.Context, productID string, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error)
	CreateProductImage(ctx context.Context, productID string, req CreateProductImageRequest) (*ProductImageResponse, error)
	ListProductImages(ctx context.Context, productID string) ([]ProductImageResponse, error)
	UpdateProductImage(ctx context.Context, id string, req UpdateProductImageRequest) (*ProductImageResponse, error)
	DeleteProductImage(ctx context.Context, id string) error
}

type service struct {
	repo        Repository
	imageSigner ImageUploadSigner
}

func NewService(repo Repository) Service {
	return NewServiceWithImageSigner(repo, nil)
}

func NewServiceWithImageSigner(repo Repository, imageSigner ImageUploadSigner) Service {
	return &service{repo: repo, imageSigner: imageSigner}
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

func (s *service) ListPublicCategories(ctx context.Context) ([]CategoryResponse, error) {
	categories, err := s.repo.ListPublicCategories(ctx)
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
		IsFeatured:  req.IsFeatured,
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
	if req.IsFeatured != nil {
		p.IsFeatured = *req.IsFeatured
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

func (s *service) ListPublicProducts(ctx context.Context, filter PublicProductFilter) (*PublicProductListResponse, error) {
	filter = normalizePublicProductFilter(filter)
	total, products, err := s.repo.ListPublicProducts(ctx, filter)
	if err != nil {
		return nil, err
	}

	resps := make([]PublicProductResponse, len(products))
	for i := range products {
		resps[i] = ToPublicProductResponse(&products[i])
	}

	return &PublicProductListResponse{
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
		Data:  resps,
	}, nil
}

func (s *service) GetPublicProductBySlug(ctx context.Context, slug string) (*PublicProductResponse, error) {
	p, err := s.repo.FindPublicProductBySlug(ctx, sanitizeSlug(slug))
	if err != nil {
		return nil, err
	}
	resp := ToPublicProductResponse(p)
	return &resp, nil
}

func normalizePublicProductFilter(filter PublicProductFilter) PublicProductFilter {
	filter.CategorySlug = sanitizeSlug(filter.CategorySlug)
	filter.Search = strings.TrimSpace(filter.Search)
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	switch filter.Sort {
	case PublicProductSortNameAsc, PublicProductSortNameDesc, PublicProductSortPriceAsc, PublicProductSortPriceDesc, PublicProductSortNewest:
		// supported
	default:
		filter.Sort = PublicProductSortNewest
	}
	return filter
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

// --- Product Images ---

func (s *service) CreateImageUploadURL(ctx context.Context, productID string, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error) {
	if s.imageSigner == nil {
		return nil, ErrImageStorageNotConfigured
	}
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}

	contentType := normalizeContentType(req.ContentType)
	ext, ok := productImageExtension(contentType)
	if !ok {
		return nil, ErrInvalidImageContentType
	}
	if req.ContentLength <= 0 || req.ContentLength > MaxProductImageUploadBytes {
		return nil, ErrInvalidImageContentLength
	}

	imageID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	objectKey := fmt.Sprintf("products/%s/%s%s", productID, imageID.String(), ext)

	uploadURL, publicURL, expiresAt, err := s.imageSigner.PresignImageUpload(ctx, objectKey, contentType, req.ContentLength)
	if err != nil {
		return nil, err
	}

	return &ImageUploadURLResponse{
		ObjectKey: objectKey,
		UploadURL: uploadURL,
		PublicURL: publicURL,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *service) CreateProductImage(ctx context.Context, productID string, req CreateProductImageRequest) (*ProductImageResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}

	imageType := strings.ToLower(strings.TrimSpace(req.ImageType))
	if !isValidProductImageType(imageType) {
		return nil, ErrInvalidProductImageType
	}

	objectKey := strings.TrimSpace(req.ObjectKey)
	if !isProductImageObjectKeyForProduct(objectKey, productID) {
		return nil, ErrInvalidImageObjectKey
	}

	images, err := s.repo.ListProductImagesByProduct(ctx, productID)
	if err != nil {
		return nil, err
	}

	isPrimary := req.IsPrimary
	if len(images) == 0 {
		isPrimary = true
	}

	image := &ProductImage{
		ProductID: productID,
		ObjectKey: objectKey,
		URL:       strings.TrimSpace(req.URL),
		AltText:   strings.TrimSpace(req.AltText),
		ImageType: imageType,
		SortOrder: req.SortOrder,
		IsPrimary: isPrimary,
	}

	if image.IsPrimary {
		if err := s.repo.UnsetPrimaryProductImages(ctx, productID, ""); err != nil {
			return nil, err
		}
	}
	if err := s.repo.CreateProductImage(ctx, image); err != nil {
		return nil, err
	}

	resp := ToProductImageResponse(image)
	return &resp, nil
}

func (s *service) ListProductImages(ctx context.Context, productID string) ([]ProductImageResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	images, err := s.repo.ListProductImagesByProduct(ctx, productID)
	if err != nil {
		return nil, err
	}
	resps := make([]ProductImageResponse, len(images))
	for i := range images {
		resps[i] = ToProductImageResponse(&images[i])
	}
	return resps, nil
}

func (s *service) UpdateProductImage(ctx context.Context, id string, req UpdateProductImageRequest) (*ProductImageResponse, error) {
	image, err := s.repo.FindProductImageByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.AltText != nil {
		image.AltText = strings.TrimSpace(*req.AltText)
	}
	if req.ImageType != nil {
		imageType := strings.ToLower(strings.TrimSpace(*req.ImageType))
		if !isValidProductImageType(imageType) {
			return nil, ErrInvalidProductImageType
		}
		image.ImageType = imageType
	}
	if req.SortOrder != nil {
		image.SortOrder = *req.SortOrder
	}
	if req.IsPrimary != nil {
		image.IsPrimary = *req.IsPrimary
	}

	if image.IsPrimary {
		if err := s.repo.UnsetPrimaryProductImages(ctx, image.ProductID, image.ID); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateProductImage(ctx, image); err != nil {
		return nil, err
	}

	resp := ToProductImageResponse(image)
	return &resp, nil
}

func (s *service) DeleteProductImage(ctx context.Context, id string) error {
	return s.repo.DeleteProductImage(ctx, id)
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

func normalizeContentType(contentType string) string {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	if contentType == "image/jpg" {
		return ProductImageContentTypeJPEG
	}
	return contentType
}

func productImageExtension(contentType string) (string, bool) {
	switch contentType {
	case ProductImageContentTypeJPEG:
		return ".jpg", true
	case ProductImageContentTypePNG:
		return ".png", true
	case ProductImageContentTypeWebP:
		return ".webp", true
	case ProductImageContentTypeGIF:
		return ".gif", true
	default:
		return "", false
	}
}

func isValidProductImageType(imageType string) bool {
	switch imageType {
	case ProductImageTypeMockup, ProductImageTypeFlatlay, ProductImageTypeLifestyle, ProductImageTypeArtwork:
		return true
	default:
		return false
	}
}

func isProductImageObjectKeyForProduct(objectKey string, productID string) bool {
	prefix := "products/" + productID + "/"
	return strings.HasPrefix(objectKey, prefix) && len(objectKey) > len(prefix)
}
