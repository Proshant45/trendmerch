package catalog

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	// Categories
	CreateCategory(ctx context.Context, req CreateCategoryRequest) (*CategoryResponse, error)
	GetCategory(ctx context.Context, id string) (*CategoryResponse, error)
	ListCategories(ctx context.Context) ([]CategoryResponse, error)
	ListPublicCategories(ctx context.Context) ([]PublicCategoryResponse, error)
	UpdateCategory(ctx context.Context, id string, req UpdateCategoryRequest) (*CategoryResponse, error)
	DeleteCategory(ctx context.Context, id string) error
	CreateCategoryImageUploadURL(ctx context.Context, categoryID string, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error)
	SetCategoryImage(ctx context.Context, categoryID string, req SetCategoryImageRequest) (*CategoryResponse, error)
	DeleteCategoryImage(ctx context.Context, categoryID string) (*CategoryResponse, error)

	// Homepage hero slides
	ListPublicHeroSlides(ctx context.Context) ([]PublicHeroSlideResponse, error)
	ListHeroSlides(ctx context.Context) ([]HeroSlideResponse, error)
	CreateHeroSlideImageUploadURL(ctx context.Context, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error)
	CreateHeroSlide(ctx context.Context, req CreateHeroSlideRequest) (*HeroSlideResponse, error)
	UpdateHeroSlide(ctx context.Context, id string, req UpdateHeroSlideRequest) (*HeroSlideResponse, error)
	DeleteHeroSlide(ctx context.Context, id string) error

	// Storefront collections and homepage composition
	CreateStorefrontCollection(ctx context.Context, req StorefrontCollectionRequest) (*StorefrontCollectionResponse, error)
	GetStorefrontCollection(ctx context.Context, id string) (*StorefrontCollectionResponse, error)
	ListStorefrontCollections(ctx context.Context) ([]StorefrontCollectionResponse, error)
	UpdateStorefrontCollection(ctx context.Context, id string, req StorefrontCollectionRequest) (*StorefrontCollectionResponse, error)
	ArchiveStorefrontCollection(ctx context.Context, id string) error
	ReplaceStorefrontCollectionProducts(ctx context.Context, id string, req ReplaceStorefrontCollectionProductsRequest) (*StorefrontCollectionResponse, error)
	GetPublicStorefrontCollection(ctx context.Context, slug string) (*PublicStorefrontCollectionResponse, error)
	ListHomepageSections(ctx context.Context) ([]HomepageSectionResponse, error)
	UpdateHomepageSection(ctx context.Context, id string, req UpdateHomepageSectionRequest) (*HomepageSectionResponse, error)
	ReorderHomepageSections(ctx context.Context, req ReorderHomepageSectionsRequest) ([]HomepageSectionResponse, error)
	GetPublicHomepage(ctx context.Context) (*PublicHomepageResponse, error)

	// Products
	CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error)
	GetProduct(ctx context.Context, id string) (*ProductResponse, error)
	ListProducts(ctx context.Context, filter ProductFilter) ([]ProductResponse, error)
	UpdateProduct(ctx context.Context, id string, req UpdateProductRequest) (*ProductResponse, error)
	SetProductSellingMode(ctx context.Context, id, mode string) (*ProductResponse, error)
	DeleteProduct(ctx context.Context, id string) error
	CreateProductContentSection(ctx context.Context, productID string, req ProductContentSectionInput) (*ProductContentSectionResponse, error)
	ListProductContentSections(ctx context.Context, productID string) ([]ProductContentSectionResponse, error)
	UpdateProductContentSection(ctx context.Context, id string, req UpdateProductContentSectionRequest) (*ProductContentSectionResponse, error)
	ReorderProductContentSections(ctx context.Context, productID string, req ReorderProductContentSectionsRequest) ([]ProductContentSectionResponse, error)
	DeleteProductContentSection(ctx context.Context, id string) error
	CreateProductSpecification(ctx context.Context, productID string, req ProductSpecificationInput) (*ProductSpecificationResponse, error)
	ListProductSpecifications(ctx context.Context, productID string) ([]ProductSpecificationResponse, error)
	UpdateProductSpecification(ctx context.Context, id string, req UpdateProductSpecificationRequest) (*ProductSpecificationResponse, error)
	ReorderProductSpecifications(ctx context.Context, productID string, req ReorderProductSpecificationsRequest) ([]ProductSpecificationResponse, error)
	DeleteProductSpecification(ctx context.Context, id string) error
	CreateProductSale(ctx context.Context, req ProductSaleRequest) (*ProductSaleResponse, error)
	ListProductSales(ctx context.Context, productID string) ([]ProductSaleResponse, error)
	UpdateProductSale(ctx context.Context, id string, req ProductSaleRequest) (*ProductSaleResponse, error)
	DeleteProductSale(ctx context.Context, id string) error

	// Public Products
	ListPublicProducts(ctx context.Context, filter PublicProductFilter) (*PublicProductListResponse, error)
	GetPublicProductBySlug(ctx context.Context, slug string) (*PublicProductResponse, error)

	// Variants
	ListVariants(ctx context.Context, productID string) ([]VariantResponse, error)
	UpdateVariantMerchandising(ctx context.Context, id string, req UpdateVariantMerchandisingRequest) (*VariantResponse, error)
	UpdateProductVariantsShippingWeight(ctx context.Context, productID string, req UpdateProductVariantsShippingWeightRequest) error
	ConfigureProductOptions(ctx context.Context, productID string, req ConfigureProductOptionsRequest) (*ProductOptionsResponse, error)

	// Product Images
	CreateImageUploadURL(ctx context.Context, productID string, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error)
	CreateProductImage(ctx context.Context, productID string, req CreateProductImageRequest) (*ProductImageResponse, error)
	ListProductImages(ctx context.Context, productID string) ([]ProductImageResponse, error)
	UpdateProductImage(ctx context.Context, id string, req UpdateProductImageRequest) (*ProductImageResponse, error)
	DeleteProductImage(ctx context.Context, id string) error
}

type service struct {
	repo            Repository
	imageSigner     ImageUploadSigner
	dropCommitments DropCommitmentReader
}

type DropCommitmentReader interface {
	IsCatalogCommitted(context.Context, string, string) (bool, error)
}

func NewService(repo Repository) Service {
	return NewServiceWithImageSigner(repo, nil)
}

func NewServiceWithImageSigner(repo Repository, imageSigner ImageUploadSigner) Service {
	return &service{repo: repo, imageSigner: imageSigner}
}

func NewServiceWithDependencies(repo Repository, imageSigner ImageUploadSigner, commitments DropCommitmentReader) Service {
	return &service{repo: repo, imageSigner: imageSigner, dropCommitments: commitments}
}

// --- Categories ---

func (s *service) CreateCategory(ctx context.Context, req CreateCategoryRequest) (*CategoryResponse, error) {
	if req.ParentCategoryID != nil {
		if _, err := s.repo.FindCategoryByID(ctx, *req.ParentCategoryID); err != nil {
			return nil, err
		}
	}
	slug := sanitizeSlug(req.Slug)
	if slug == "" {
		slug = slugify(req.Name)
	}

	cat := &Category{
		ParentCategoryID: req.ParentCategoryID,
		Name:             strings.TrimSpace(req.Name),
		Slug:             slug,
		Description:      strings.TrimSpace(req.Description),
		SortOrder:        req.SortOrder,
		Status:           CategoryStatusActive,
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

func (s *service) ListPublicCategories(ctx context.Context) ([]PublicCategoryResponse, error) {
	categories, err := s.repo.ListPublicCategories(ctx)
	if err != nil {
		return nil, err
	}

	resps := make([]PublicCategoryResponse, len(categories))
	for i := range categories {
		resps[i] = ToPublicCategoryResponse(&categories[i])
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
	if req.ParentCategoryID.Set {
		if req.ParentCategoryID.Value == id {
			return nil, ErrCategoryCycle
		}
		if req.ParentCategoryID.Value == "" {
			cat.ParentCategoryID = nil
		} else {
			if err := s.ensureCategoryIsNotDescendant(ctx, id, req.ParentCategoryID.Value); err != nil {
				return nil, err
			}
			parentID := req.ParentCategoryID.Value
			cat.ParentCategoryID = &parentID
		}
	}

	if err := s.repo.UpdateCategory(ctx, cat); err != nil {
		return nil, err
	}

	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *service) ensureCategoryIsNotDescendant(ctx context.Context, categoryID, proposedParentID string) error {
	visited := map[string]bool{}
	currentID := proposedParentID
	for currentID != "" {
		if currentID == categoryID || visited[currentID] {
			return ErrCategoryCycle
		}
		visited[currentID] = true
		category, err := s.repo.FindCategoryByID(ctx, currentID)
		if err != nil {
			return err
		}
		if category.ParentCategoryID == nil {
			return nil
		}
		currentID = *category.ParentCategoryID
	}
	return nil
}

func (s *service) CreateCategoryImageUploadURL(ctx context.Context, categoryID string, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error) {
	if _, err := s.repo.FindCategoryByID(ctx, categoryID); err != nil {
		return nil, err
	}
	return s.createMediaUploadURL(ctx, fmt.Sprintf("categories/%s", categoryID), req)
}

func (s *service) SetCategoryImage(ctx context.Context, categoryID string, req SetCategoryImageRequest) (*CategoryResponse, error) {
	cat, err := s.repo.FindCategoryByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	objectKey := strings.TrimSpace(req.ObjectKey)
	if !strings.HasPrefix(objectKey, "categories/"+categoryID+"/") || strings.TrimSpace(req.URL) == "" {
		return nil, ErrInvalidImageObjectKey
	}
	cat.ImageObjectKey, cat.ImageURL, cat.ImageAltText = objectKey, strings.TrimSpace(req.URL), strings.TrimSpace(req.AltText)
	if err := s.repo.UpdateCategory(ctx, cat); err != nil {
		return nil, err
	}
	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *service) DeleteCategoryImage(ctx context.Context, categoryID string) (*CategoryResponse, error) {
	cat, err := s.repo.FindCategoryByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	cat.ImageObjectKey, cat.ImageURL, cat.ImageAltText = "", "", ""
	if err := s.repo.UpdateCategory(ctx, cat); err != nil {
		return nil, err
	}
	resp := ToCategoryResponse(cat)
	return &resp, nil
}

func (s *service) ListPublicHeroSlides(ctx context.Context) ([]PublicHeroSlideResponse, error) {
	slides, err := s.repo.ListPublicHeroSlides(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PublicHeroSlideResponse, len(slides))
	for i := range slides {
		out[i] = ToPublicHeroSlideResponse(&slides[i])
	}
	return out, nil
}

func (s *service) ListHeroSlides(ctx context.Context) ([]HeroSlideResponse, error) {
	slides, err := s.repo.ListHeroSlides(ctx)
	if err != nil {
		return nil, err
	}
	return heroSlideResponses(slides), nil
}

func (s *service) CreateHeroSlideImageUploadURL(ctx context.Context, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error) {
	return s.createMediaUploadURL(ctx, "hero-slides", req)
}

func (s *service) createMediaUploadURL(ctx context.Context, prefix string, req CreateImageUploadURLRequest) (*ImageUploadURLResponse, error) {
	if s.imageSigner == nil {
		return nil, ErrImageStorageNotConfigured
	}
	contentType := normalizeContentType(req.ContentType)
	ext, ok := productImageExtension(contentType)
	if !ok {
		return nil, ErrInvalidImageContentType
	}
	if req.ContentLength <= 0 || req.ContentLength > MaxProductImageUploadBytes {
		return nil, ErrInvalidImageContentLength
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	objectKey := fmt.Sprintf("%s/%s%s", strings.TrimSuffix(prefix, "/"), id.String(), ext)
	uploadURL, publicURL, expiresAt, err := s.imageSigner.PresignImageUpload(ctx, objectKey, contentType, req.ContentLength)
	if err != nil {
		return nil, err
	}
	return &ImageUploadURLResponse{ObjectKey: objectKey, UploadURL: uploadURL, PublicURL: publicURL, ExpiresAt: expiresAt}, nil
}

func (s *service) CreateHeroSlide(ctx context.Context, req CreateHeroSlideRequest) (*HeroSlideResponse, error) {
	slide := &HeroSlide{DesktopObjectKey: strings.TrimSpace(req.DesktopObjectKey), DesktopImageURL: strings.TrimSpace(req.DesktopImageURL), MobileObjectKey: strings.TrimSpace(req.MobileObjectKey), MobileImageURL: strings.TrimSpace(req.MobileImageURL), AltText: strings.TrimSpace(req.AltText), DestinationURL: strings.TrimSpace(req.DestinationURL), SortOrder: req.SortOrder, Status: normalizeHeroStatus(req.Status)}
	if err := validateHeroSlide(slide); err != nil {
		return nil, err
	}
	if err := s.repo.CreateHeroSlide(ctx, slide); err != nil {
		return nil, err
	}
	resp := ToHeroSlideResponse(slide)
	return &resp, nil
}

func (s *service) UpdateHeroSlide(ctx context.Context, id string, req UpdateHeroSlideRequest) (*HeroSlideResponse, error) {
	slide, err := s.findHeroSlide(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.DesktopObjectKey != nil {
		slide.DesktopObjectKey = strings.TrimSpace(*req.DesktopObjectKey)
	}
	if req.DesktopImageURL != nil {
		slide.DesktopImageURL = strings.TrimSpace(*req.DesktopImageURL)
	}
	if req.MobileObjectKey != nil {
		slide.MobileObjectKey = strings.TrimSpace(*req.MobileObjectKey)
	}
	if req.MobileImageURL != nil {
		slide.MobileImageURL = strings.TrimSpace(*req.MobileImageURL)
	}
	if req.AltText != nil {
		slide.AltText = strings.TrimSpace(*req.AltText)
	}
	if req.DestinationURL != nil {
		slide.DestinationURL = strings.TrimSpace(*req.DestinationURL)
	}
	if req.SortOrder != nil {
		slide.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		slide.Status = normalizeHeroStatus(*req.Status)
	}
	if err := validateHeroSlide(slide); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateHeroSlide(ctx, slide); err != nil {
		return nil, err
	}
	resp := ToHeroSlideResponse(slide)
	return &resp, nil
}

func (s *service) DeleteHeroSlide(ctx context.Context, id string) error {
	slide, err := s.findHeroSlide(ctx, id)
	if err != nil {
		return err
	}
	now := time.Now()
	slide.DeletedAt, slide.Status = &now, HeroSlideStatusInactive
	return s.repo.ArchiveHeroSlide(ctx, slide)
}

func (s *service) findHeroSlide(ctx context.Context, id string) (*HeroSlide, error) {
	return s.repo.FindHeroSlideByID(ctx, id)
}

func heroSlideResponses(slides []HeroSlide) []HeroSlideResponse {
	out := make([]HeroSlideResponse, len(slides))
	for i := range slides {
		out[i] = ToHeroSlideResponse(&slides[i])
	}
	return out
}
func normalizeHeroStatus(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return HeroSlideStatusInactive
	}
	return value
}
func validateHeroSlide(slide *HeroSlide) error {
	if slide.SortOrder < 0 {
		return ErrInvalidSortOrder
	}
	if slide.Status != HeroSlideStatusActive && slide.Status != HeroSlideStatusInactive {
		return ErrInvalidStatus
	}
	if slide.DestinationURL != "" && !isSafeInternalDestination(slide.DestinationURL) {
		return ErrInvalidDestinationURL
	}
	if slide.DesktopObjectKey != "" && !strings.HasPrefix(slide.DesktopObjectKey, "hero-slides/") {
		return ErrInvalidImageObjectKey
	}
	if slide.MobileObjectKey != "" && !strings.HasPrefix(slide.MobileObjectKey, "hero-slides/") {
		return ErrInvalidImageObjectKey
	}
	if slide.Status == HeroSlideStatusActive && (slide.DesktopObjectKey == "" || slide.DesktopImageURL == "" || slide.AltText == "" || slide.DestinationURL == "") {
		return ErrHeroSlideNotActivatable
	}
	return nil
}
func isSafeInternalDestination(value string) bool {
	if !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || strings.Contains(value, "\\") || strings.ContainsAny(value, "\r\n\t") {
		return false
	}
	parsed, err := url.ParseRequestURI(value)
	return err == nil && parsed.Scheme == "" && parsed.Host == ""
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
	sections, err := normalizeContentSections("", req.ContentSections)
	if err != nil {
		return nil, err
	}

	slug := sanitizeSlug(req.Slug)
	if slug == "" {
		slug = slugify(req.Name)
	}

	p := &Product{
		CategoryID:       req.CategoryID,
		ProductCode:      newProductCode(req.Name),
		Name:             strings.TrimSpace(req.Name),
		Slug:             slug,
		Description:      strings.TrimSpace(req.Description),
		ShortDescription: strings.TrimSpace(req.ShortDescription),
		LongDescription:  strings.TrimSpace(req.LongDescription),
		BasePrice:        *req.BasePrice,
		IsFeatured:       req.IsFeatured,
		Status:           ProductStatusDraft,
	}

	if len(sections) > 0 {
		for i := range sections {
			sections[i].ProductID = p.ID
		}
	}
	if err := s.persistCreatedProduct(ctx, p, sections); err != nil {
		return nil, err
	}
	p.ContentSections = sections

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *service) ConfigureProductOptions(ctx context.Context, productID string, req ConfigureProductOptionsRequest) (*ProductOptionsResponse, error) {
	if committed, err := s.dropCatalogCommitted(ctx, productID, ""); err != nil {
		return nil, err
	} else if committed {
		return nil, ErrDropCatalogCommitted
	}
	product, err := s.repo.FindProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}
	existing, err := s.repo.ListProductOptions(ctx, productID)
	if err != nil {
		return nil, err
	}
	axesChanged := optionAxesChanged(existing, req.Options)
	existingOptions := map[string]ProductOption{}
	existingOptionsByID := map[string]ProductOption{}
	for _, option := range existing {
		existingOptions[strings.ToLower(option.Name)] = option
		existingOptionsByID[option.ID] = option
	}
	options := make([]ProductOption, len(req.Options))
	seenNames := map[string]bool{}
	for i, input := range req.Options {
		name := strings.TrimSpace(input.Name)
		key := strings.ToLower(name)
		if name == "" || seenNames[key] {
			return nil, ErrInvalidProductOption
		}
		seenNames[key] = true
		presentation := strings.ToLower(strings.TrimSpace(input.PresentationType))
		if presentation == "" {
			presentation = OptionPresentationText
		}
		if presentation != OptionPresentationText && presentation != OptionPresentationColor && presentation != OptionPresentationImage {
			return nil, ErrInvalidProductOption
		}
		optionID := input.ID
		existingOption, matchedOption := existingOptions[key]
		if optionID != "" {
			ownedOption, owned := existingOptionsByID[optionID]
			if !owned || (!matchedOption && !strings.EqualFold(ownedOption.Name, name)) {
				return nil, ErrInvalidProductOption
			}
			existingOption, matchedOption = ownedOption, true
		}
		if optionID == "" && matchedOption {
			optionID = existingOption.ID
		}
		if optionID == "" {
			optionID = newUUID()
		}
		option := ProductOption{ID: optionID, ProductID: productID, Name: name, PresentationType: presentation, SortOrder: input.SortOrder, Active: true}
		seenValues := map[string]bool{}
		existingValues := map[string]ProductOptionValue{}
		existingValuesByID := map[string]ProductOptionValue{}
		if matchedOption {
			for _, value := range existingOption.Values {
				existingValues[strings.ToLower(value.Label)] = value
				existingValuesByID[value.ID] = value
			}
		}
		for _, valueInput := range input.Values {
			label := strings.TrimSpace(valueInput.Label)
			valueKey := strings.ToLower(label)
			if label == "" || seenValues[valueKey] {
				return nil, ErrInvalidOptionValue
			}
			seenValues[valueKey] = true
			valueID := valueInput.ID
			if valueID != "" {
				if _, owned := existingValuesByID[valueID]; !owned {
					return nil, ErrInvalidOptionValue
				}
			}
			if existingValue, ok := existingValues[valueKey]; valueID == "" && ok {
				valueID = existingValue.ID
			}
			if valueID == "" {
				valueID = newUUID()
			}
			swatchHex := strings.TrimSpace(valueInput.SwatchHex)
			imageURL := strings.TrimSpace(valueInput.ImageURL)
			switch presentation {
			case OptionPresentationColor:
				if !regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`).MatchString(swatchHex) {
					return nil, ErrInvalidOptionValue
				}
				imageURL = ""
			case OptionPresentationImage:
				parsedURL, parseErr := url.ParseRequestURI(imageURL)
				if parseErr != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
					return nil, ErrInvalidOptionValue
				}
				swatchHex = ""
			default:
				swatchHex, imageURL = "", ""
			}
			option.Values = append(option.Values, ProductOptionValue{ID: valueID, ProductOptionID: optionID, Label: label, SwatchHex: swatchHex, ImageURL: imageURL, SortOrder: valueInput.SortOrder, Active: true})
		}
		options[i] = option
	}
	combinations, err := BuildVariantCombinations(options, MaxGeneratedVariants)
	if err != nil {
		return nil, err
	}
	storedOptions, variants, err := s.repo.ConfigureProductOptions(ctx, productID, options, combinations, axesChanged)
	if err != nil {
		return nil, err
	}
	response := &ProductOptionsResponse{Options: storedOptions}
	for i := range variants {
		response.Variants = append(response.Variants, ToVariantResponse(&variants[i], product.BasePrice))
	}
	return response, nil
}

func optionAxesChanged(existing []ProductOption, requested []ProductOptionInput) bool {
	if len(existing) != len(requested) {
		return true
	}
	existingNames := make(map[string]struct{}, len(existing))
	for _, option := range existing {
		existingNames[strings.ToLower(strings.TrimSpace(option.Name))] = struct{}{}
	}
	for _, option := range requested {
		if _, ok := existingNames[strings.ToLower(strings.TrimSpace(option.Name))]; !ok {
			return true
		}
	}
	return false
}

func productCode(name string) string {
	var builder strings.Builder
	for _, char := range strings.ToUpper(name) {
		if char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' {
			builder.WriteRune(char)
		}
		if builder.Len() == 8 {
			break
		}
	}
	if builder.Len() < 3 {
		builder.WriteString("PRD")
	}
	return builder.String()
}

func newProductCode(name string) string {
	id := strings.ReplaceAll(newUUID(), "-", "")
	return productCode(name) + strings.ToUpper(id[len(id)-6:])
}

func newUUID() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id.String()
}

func (s *service) GetProduct(ctx context.Context, id string) (*ProductResponse, error) {
	p, err := s.repo.FindProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	detail := *p
	detail.Specifications, err = s.repo.ListProductSpecifications(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	resp := ToProductResponse(&detail)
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
	if req.Status != nil && *req.Status != ProductStatusActive {
		if committed, checkErr := s.dropCatalogCommitted(ctx, id, ""); checkErr != nil {
			return nil, checkErr
		} else if committed {
			return nil, ErrDropCatalogCommitted
		}
	}
	var replacementSections []ProductContentSection
	if req.ContentSections != nil {
		replacementSections, err = normalizeContentSections(p.ID, *req.ContentSections)
		if err != nil {
			return nil, err
		}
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
	if req.ShortDescription != nil {
		p.ShortDescription = strings.TrimSpace(*req.ShortDescription)
	}
	if req.LongDescription != nil {
		p.LongDescription = strings.TrimSpace(*req.LongDescription)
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
		if status == ProductStatusActive {
			if err := s.validateProductActivation(ctx, p); err != nil {
				return nil, err
			}
		}
		if p.Status == ProductStatusArchived && status != ProductStatusArchived {
			return nil, ErrInvalidStatus
		}
		p.Status = status
	}
	if p.Status == ProductStatusActive {
		if err := s.validateProductActivation(ctx, p); err != nil {
			return nil, err
		}
	}

	if err := s.persistUpdatedProduct(ctx, p, replacementSections, req.ContentSections != nil); err != nil {
		return nil, err
	}
	if req.ContentSections != nil {
		p.ContentSections = replacementSections
	}

	resp := ToProductResponse(p)
	return &resp, nil
}

func (s *service) SetProductSellingMode(ctx context.Context, id, mode string) (*ProductResponse, error) {
	mode = strings.TrimSpace(strings.ToLower(mode))
	if mode != "ready_stock" && mode != "unavailable" {
		return nil, ErrInvalidSellingMode
	}
	if err := s.repo.SetProductSellingMode(ctx, id, mode); err != nil {
		return nil, err
	}
	product, err := s.repo.FindProductByID(ctx, id)
	if err != nil {
		return nil, err
	}
	response := ToProductResponse(product)
	return &response, nil
}

func normalizeContentSections(productID string, inputs []ProductContentSectionInput) ([]ProductContentSection, error) {
	sections := make([]ProductContentSection, len(inputs))
	for i, input := range inputs {
		sectionType, title, body := strings.TrimSpace(input.SectionType), strings.TrimSpace(input.Title), strings.TrimSpace(input.Body)
		if sectionType == "" || title == "" || body == "" || input.SortOrder < 0 {
			return nil, ErrInvalidProductContent
		}
		sections[i] = ProductContentSection{ProductID: productID, SectionType: sectionType, Title: title, Body: body, SortOrder: input.SortOrder}
	}
	return sections, nil
}

func (s *service) CreateProductContentSection(ctx context.Context, productID string, req ProductContentSectionInput) (*ProductContentSectionResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	sections, err := normalizeContentSections(productID, []ProductContentSectionInput{req})
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateProductContentSection(ctx, &sections[0]); err != nil {
		return nil, err
	}
	resp := ToProductContentSectionResponse(&sections[0])
	return &resp, nil
}

func (s *service) ListProductContentSections(ctx context.Context, productID string) ([]ProductContentSectionResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	sections, err := s.repo.ListProductContentSections(ctx, productID)
	if err != nil {
		return nil, err
	}
	return ToProductContentSectionResponses(sections), nil
}

func (s *service) UpdateProductContentSection(ctx context.Context, id string, req UpdateProductContentSectionRequest) (*ProductContentSectionResponse, error) {
	existing, err := s.repo.FindProductContentSectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	sections, err := normalizeContentSections(existing.ProductID, []ProductContentSectionInput{{SectionType: req.SectionType, Title: req.Title, Body: req.Body, SortOrder: existing.SortOrder}})
	if err != nil {
		return nil, err
	}
	updated := sections[0]
	updated.ID, updated.CreatedAt = existing.ID, existing.CreatedAt
	if err := s.repo.UpdateProductContentSection(ctx, &updated); err != nil {
		return nil, err
	}
	resp := ToProductContentSectionResponse(&updated)
	return &resp, nil
}

func (s *service) ReorderProductContentSections(ctx context.Context, productID string, req ReorderProductContentSectionsRequest) ([]ProductContentSectionResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(req.SectionIDs))
	for _, id := range req.SectionIDs {
		if strings.TrimSpace(id) == "" || seen[id] {
			return nil, ErrInvalidProductContent
		}
		seen[id] = true
	}
	reorder := func(repo Repository) error { return repo.ReorderProductContentSections(ctx, productID, req.SectionIDs) }
	var err error
	if s.repo.DB() == nil {
		err = reorder(s.repo)
	} else {
		err = s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error { return reorder(s.repo.WithTx(tx)) })
	}
	if err != nil {
		return nil, err
	}
	return s.ListProductContentSections(ctx, productID)
}

func (s *service) DeleteProductContentSection(ctx context.Context, id string) error {
	return s.repo.DeleteProductContentSection(ctx, id)
}

func (s *service) persistCreatedProduct(ctx context.Context, product *Product, sections []ProductContentSection) error {
	if len(sections) == 0 || s.repo.DB() == nil {
		if err := s.repo.CreateProduct(ctx, product); err != nil {
			return err
		}
		if len(sections) > 0 {
			for i := range sections {
				sections[i].ProductID = product.ID
			}
			return s.repo.ReplaceProductContentSections(ctx, product.ID, sections)
		}
		return nil
	}
	return s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if err := repo.CreateProduct(ctx, product); err != nil {
			return err
		}
		for i := range sections {
			sections[i].ProductID = product.ID
		}
		return repo.ReplaceProductContentSections(ctx, product.ID, sections)
	})
}

func (s *service) persistUpdatedProduct(ctx context.Context, product *Product, sections []ProductContentSection, replaceSections bool) error {
	if !replaceSections || s.repo.DB() == nil {
		if err := s.repo.UpdateProduct(ctx, product); err != nil {
			return err
		}
		if replaceSections {
			return s.repo.ReplaceProductContentSections(ctx, product.ID, sections)
		}
		return nil
	}
	return s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.repo.WithTx(tx)
		if err := repo.UpdateProduct(ctx, product); err != nil {
			return err
		}
		return repo.ReplaceProductContentSections(ctx, product.ID, sections)
	})
}

func (s *service) CreateProductSale(ctx context.Context, req ProductSaleRequest) (*ProductSaleResponse, error) {
	sale, err := s.validateProductSale(ctx, "", req)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateProductSale(ctx, sale); err != nil {
		return nil, err
	}
	resp := ToProductSaleResponse(sale)
	return &resp, nil
}

func (s *service) ListProductSales(ctx context.Context, productID string) ([]ProductSaleResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	sales, err := s.repo.ListProductSales(ctx, productID)
	if err != nil {
		return nil, err
	}
	return ToProductSaleResponses(sales), nil
}

func (s *service) UpdateProductSale(ctx context.Context, id string, req ProductSaleRequest) (*ProductSaleResponse, error) {
	existing, err := s.repo.FindProductSaleByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.ProductID == "" {
		req.ProductID = existing.ProductID
	}
	sale, err := s.validateProductSale(ctx, id, req)
	if err != nil {
		return nil, err
	}
	sale.ID, sale.CreatedAt = existing.ID, existing.CreatedAt
	if err := s.repo.UpdateProductSale(ctx, sale); err != nil {
		return nil, err
	}
	resp := ToProductSaleResponse(sale)
	return &resp, nil
}

func (s *service) DeleteProductSale(ctx context.Context, id string) error {
	return s.repo.DeleteProductSale(ctx, id)
}

func (s *service) validateProductSale(ctx context.Context, excludeID string, req ProductSaleRequest) (*ProductSale, error) {
	product, err := s.repo.FindProductByID(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}
	regularPrice := product.BasePrice
	if req.VariantID != nil {
		variant, err := s.repo.FindVariantByID(ctx, *req.VariantID)
		if err != nil || variant.ProductID != product.ID {
			return nil, ErrInvalidProductSale
		}
		if variant.PriceOverride != nil {
			regularPrice = *variant.PriceOverride
		}
	}
	if req.SalePrice < 0 || req.SalePrice >= regularPrice || !req.EndsAt.After(req.StartsAt) {
		return nil, ErrInvalidProductSale
	}
	existing, err := s.repo.ListProductSales(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}
	for i := range existing {
		other := existing[i]
		if other.ID == excludeID || !other.Active || !req.Active {
			continue
		}
		sameTarget := (other.VariantID == nil && req.VariantID == nil) || (other.VariantID != nil && req.VariantID != nil && *other.VariantID == *req.VariantID)
		if sameTarget && req.StartsAt.Before(other.EndsAt) && other.StartsAt.Before(req.EndsAt) {
			return nil, ErrOverlappingProductSale
		}
	}
	return &ProductSale{ProductID: req.ProductID, VariantID: req.VariantID, SalePrice: req.SalePrice, Label: strings.TrimSpace(req.Label), StartsAt: req.StartsAt.UTC(), EndsAt: req.EndsAt.UTC(), Active: req.Active}, nil
}

func (s *service) validateProductActivation(ctx context.Context, product *Product) error {
	categoryID := product.CategoryID
	visited := map[string]bool{}
	for categoryID != "" {
		if visited[categoryID] {
			return ErrCategoryCycle
		}
		visited[categoryID] = true
		category, err := s.repo.FindCategoryByID(ctx, categoryID)
		if err != nil || category.Status != CategoryStatusActive {
			return ErrProductNotActivatable
		}
		if category.ParentCategoryID == nil {
			break
		}
		categoryID = *category.ParentCategoryID
	}
	hasVariant := false
	for _, variant := range product.Variants {
		if variant.Active && (variant.PriceOverride == nil || *variant.PriceOverride >= 0) {
			hasVariant = true
			break
		}
	}
	hasPrimaryImage := false
	for _, image := range product.Images {
		if image.IsPrimary {
			hasPrimaryImage = true
			break
		}
	}
	if !hasVariant || !hasPrimaryImage || product.BasePrice < 0 {
		return ErrProductNotActivatable
	}
	return nil
}

func (s *service) DeleteProduct(ctx context.Context, id string) error {
	if committed, err := s.dropCatalogCommitted(ctx, id, ""); err != nil {
		return err
	} else if committed {
		return ErrDropCatalogCommitted
	}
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
	detail := *p
	detail.Specifications, err = s.repo.ListProductSpecifications(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	resp := ToPublicProductResponse(&detail)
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
	case PublicProductSortNameAsc, PublicProductSortNameDesc, PublicProductSortPriceAsc, PublicProductSortPriceDesc, PublicProductSortNewest, PublicProductSortRelevance:
		// supported
	default:
		filter.Sort = PublicProductSortNewest
	}
	return filter
}

// --- Variants ---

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

func (s *service) UpdateVariantMerchandising(ctx context.Context, id string, req UpdateVariantMerchandisingRequest) (*VariantResponse, error) {
	v, err := s.repo.FindVariantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Active != nil && !*req.Active {
		if committed, checkErr := s.dropCatalogCommitted(ctx, v.ProductID, id); checkErr != nil {
			return nil, checkErr
		} else if committed {
			return nil, ErrDropCatalogCommitted
		}
	}
	p, err := s.repo.FindProductByID(ctx, v.ProductID)
	if err != nil {
		return nil, err
	}
	if req.PriceOverride.Set {
		if !req.PriceOverride.Valid {
			v.PriceOverride = nil
		} else if req.PriceOverride.Value < 0 {
			return nil, ErrInvalidPrice
		} else {
			price := req.PriceOverride.Value
			v.PriceOverride = &price
		}
	}
	if req.ShippingWeightGrams.Set {
		if !req.ShippingWeightGrams.Valid {
			v.ShippingWeightGrams = nil
		} else if req.ShippingWeightGrams.Value <= 0 {
			return nil, ErrInvalidPrice
		} else {
			weight := req.ShippingWeightGrams.Value
			v.ShippingWeightGrams = &weight
		}
	}
	if req.Active != nil && !*req.Active && v.Active && p.Status == ProductStatusActive {
		variants, err := s.repo.ListVariantsByProduct(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		activeOthers := false
		for i := range variants {
			if variants[i].ID != v.ID && variants[i].Active {
				activeOthers = true
				break
			}
		}
		if !activeOthers {
			return nil, ErrLastActiveVariant
		}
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

func (s *service) dropCatalogCommitted(ctx context.Context, productID, variantID string) (bool, error) {
	if s.dropCommitments == nil {
		return false, nil
	}
	return s.dropCommitments.IsCatalogCommitted(ctx, productID, variantID)
}

func (s *service) UpdateProductVariantsShippingWeight(ctx context.Context, productID string, req UpdateProductVariantsShippingWeightRequest) error {
	if req.ShippingWeightGrams <= 0 {
		return ErrInvalidShippingWeight
	}
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return err
	}
	if err := s.repo.UpdateProductVariantsShippingWeight(ctx, productID, req.ShippingWeightGrams); err != nil {
		return err
	}
	return nil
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
		if err := s.repo.CreateProductImageReplacingPrimary(ctx, image); err != nil {
			return nil, err
		}
	} else if err := s.repo.CreateProductImage(ctx, image); err != nil {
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
		if image.IsPrimary && !*req.IsPrimary {
			product, err := s.repo.FindProductByID(ctx, image.ProductID)
			if err != nil {
				return nil, err
			}
			if product.Status == ProductStatusActive {
				return nil, ErrProductNotActivatable
			}
		}
		image.IsPrimary = *req.IsPrimary
	}

	if image.IsPrimary {
		if err := s.repo.UpdateProductImageReplacingPrimary(ctx, image); err != nil {
			return nil, err
		}
	} else if err := s.repo.UpdateProductImage(ctx, image); err != nil {
		return nil, err
	}

	resp := ToProductImageResponse(image)
	return &resp, nil
}

func (s *service) DeleteProductImage(ctx context.Context, id string) error {
	image, err := s.repo.FindProductImageByID(ctx, id)
	if err != nil {
		return err
	}
	if image.IsPrimary {
		product, err := s.repo.FindProductByID(ctx, image.ProductID)
		if err != nil {
			return err
		}
		if product.Status == ProductStatusActive {
			return ErrProductNotActivatable
		}
	}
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
