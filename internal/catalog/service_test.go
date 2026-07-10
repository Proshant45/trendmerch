package catalog

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

type fakeRepository struct {
	categories map[string]*Category
	products   map[string]*Product
	variants   map[string]*ProductVariant
	images     map[string]*ProductImage
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		categories: make(map[string]*Category),
		products:   make(map[string]*Product),
		variants:   make(map[string]*ProductVariant),
		images:     make(map[string]*ProductImage),
	}
}

func (r *fakeRepository) DB() *gorm.DB { return nil }

func (r *fakeRepository) WithTx(tx *gorm.DB) Repository { return r }

func (r *fakeRepository) CreateCategory(ctx context.Context, cat *Category) error {
	if cat.ID == "" {
		cat.ID = "cat-" + cat.Slug
	}
	for _, c := range r.categories {
		if c.Slug == cat.Slug {
			return ErrDuplicateSlug
		}
	}
	r.categories[cat.ID] = cat
	return nil
}

func (r *fakeRepository) FindCategoryByID(ctx context.Context, id string) (*Category, error) {
	cat, ok := r.categories[id]
	if !ok || cat.DeletedAt != nil {
		return nil, ErrCategoryNotFound
	}
	return cat, nil
}

func (r *fakeRepository) FindCategoryBySlug(ctx context.Context, slug string) (*Category, error) {
	for _, c := range r.categories {
		if c.Slug == slug && c.DeletedAt == nil {
			return c, nil
		}
	}
	return nil, ErrCategoryNotFound
}

func (r *fakeRepository) ListCategories(ctx context.Context) ([]Category, error) {
	var cats []Category
	for _, c := range r.categories {
		if c.DeletedAt != nil {
			continue
		}
		cats = append(cats, *c)
	}
	return cats, nil
}

func (r *fakeRepository) ListPublicCategories(ctx context.Context) ([]Category, error) {
	var cats []Category
	for _, c := range r.categories {
		if c.DeletedAt != nil || c.Status != CategoryStatusActive {
			continue
		}
		cats = append(cats, *c)
	}
	return cats, nil
}

func (r *fakeRepository) UpdateCategory(ctx context.Context, cat *Category) error {
	for _, c := range r.categories {
		if c.ID != cat.ID && c.Slug == cat.Slug {
			return ErrDuplicateSlug
		}
	}
	r.categories[cat.ID] = cat
	return nil
}

func (r *fakeRepository) DeleteCategory(ctx context.Context, id string) error {
	cat, ok := r.categories[id]
	if !ok || cat.DeletedAt != nil {
		return ErrCategoryNotFound
	}
	now := time.Now()
	cat.Status = CategoryStatusInactive
	cat.DeletedAt = &now
	return nil
}

func (r *fakeRepository) HasProducts(ctx context.Context, categoryID string) (bool, error) {
	for _, p := range r.products {
		if p.CategoryID == categoryID && p.Status != ProductStatusArchived {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeRepository) CreateProduct(ctx context.Context, p *Product) error {
	if p.ID == "" {
		p.ID = "prod-" + p.Slug
	}
	for _, pr := range r.products {
		if pr.Slug == p.Slug {
			return ErrDuplicateSlug
		}
	}
	r.products[p.ID] = p
	return nil
}

func (r *fakeRepository) FindProductByID(ctx context.Context, id string) (*Product, error) {
	p, ok := r.products[id]
	if !ok || p.Status == ProductStatusArchived {
		return nil, ErrProductNotFound
	}
	r.populateProductRelations(p)
	return p, nil
}

func (r *fakeRepository) FindProductBySlug(ctx context.Context, slug string) (*Product, error) {
	for _, p := range r.products {
		if p.Slug == slug && p.Status != ProductStatusArchived {
			r.populateProductRelations(p)
			return p, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *fakeRepository) FindPublicProductBySlug(ctx context.Context, slug string) (*Product, error) {
	for _, p := range r.products {
		if p.Slug == slug && p.Status == ProductStatusActive {
			r.populateProductRelations(p)
			return p, nil
		}
	}
	return nil, ErrProductNotFound
}

func (r *fakeRepository) ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error) {
	var prods []Product
	for _, p := range r.products {
		if p.Status == ProductStatusArchived {
			continue
		}
		if filter.CategoryID != "" && p.CategoryID != filter.CategoryID {
			continue
		}
		if filter.Status != "" && p.Status != filter.Status {
			continue
		}
		r.populateProductRelations(p)
		prods = append(prods, *p)
	}
	return prods, nil
}

func (r *fakeRepository) ListPublicProducts(ctx context.Context, filter PublicProductFilter) (int64, []Product, error) {
	var prods []Product
	for _, p := range r.products {
		if p.Status != ProductStatusActive {
			continue
		}
		if filter.CategorySlug != "" {
			cat, ok := r.categories[p.CategoryID]
			if !ok || cat.Slug != filter.CategorySlug || cat.DeletedAt != nil || cat.Status != CategoryStatusActive {
				continue
			}
		}
		if filter.Featured != nil && p.IsFeatured != *filter.Featured {
			continue
		}
		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(p.Name), search) && !strings.Contains(strings.ToLower(p.Description), search) {
				continue
			}
		}
		r.populateProductRelations(p)
		prods = append(prods, *p)
	}

	sort.Slice(prods, func(i, j int) bool {
		switch filter.Sort {
		case PublicProductSortNameAsc:
			return prods[i].Name < prods[j].Name
		case PublicProductSortNameDesc:
			return prods[i].Name > prods[j].Name
		case PublicProductSortPriceAsc:
			return prods[i].BasePrice < prods[j].BasePrice
		case PublicProductSortPriceDesc:
			return prods[i].BasePrice > prods[j].BasePrice
		default:
			return prods[i].CreatedAt.After(prods[j].CreatedAt)
		}
	})

	total := int64(len(prods))
	start := (filter.Page - 1) * filter.Limit
	if start >= len(prods) {
		return total, []Product{}, nil
	}
	end := start + filter.Limit
	if end > len(prods) {
		end = len(prods)
	}
	return total, prods[start:end], nil
}

func (r *fakeRepository) UpdateProduct(ctx context.Context, p *Product) error {
	for _, pr := range r.products {
		if pr.ID != p.ID && pr.Slug == p.Slug {
			return ErrDuplicateSlug
		}
	}
	r.products[p.ID] = p
	return nil
}

func (r *fakeRepository) DeleteProduct(ctx context.Context, id string) error {
	p, ok := r.products[id]
	if !ok {
		return ErrProductNotFound
	}
	p.Status = ProductStatusArchived
	return nil
}

func (r *fakeRepository) CreateVariant(ctx context.Context, v *ProductVariant) error {
	if v.ID == "" {
		v.ID = "var-" + v.Size + "-" + v.ColorName
	}
	if !v.Active {
		v.Active = true
	}
	for _, vr := range r.variants {
		if vr.ProductID == v.ProductID && vr.Size == v.Size && vr.ColorName == v.ColorName && vr.TShirtType == v.TShirtType {
			return ErrDuplicateVariant
		}
	}
	r.variants[v.ID] = v
	return nil
}

func (r *fakeRepository) FindVariantByID(ctx context.Context, id string) (*ProductVariant, error) {
	v, ok := r.variants[id]
	if !ok {
		return nil, ErrVariantNotFound
	}
	return v, nil
}

func (r *fakeRepository) ListVariantsByProduct(ctx context.Context, productID string) ([]ProductVariant, error) {
	var vars []ProductVariant
	for _, v := range r.variants {
		if v.ProductID == productID {
			vars = append(vars, *v)
		}
	}
	return vars, nil
}

func (r *fakeRepository) UpdateVariant(ctx context.Context, v *ProductVariant) error {
	for _, vr := range r.variants {
		if vr.ID != v.ID && vr.ProductID == v.ProductID && vr.Size == v.Size && vr.ColorName == v.ColorName && vr.TShirtType == v.TShirtType {
			return ErrDuplicateVariant
		}
	}
	r.variants[v.ID] = v
	return nil
}

func (r *fakeRepository) ReserveStock(ctx context.Context, variantID string, quantity int) error {
	v, err := r.FindVariantByID(ctx, variantID)
	if err != nil || !v.Active || v.AvailableStock() < quantity {
		return ErrInsufficientStock
	}
	v.ReservedQuantity += quantity
	return nil
}

func (r *fakeRepository) ReleaseStock(ctx context.Context, variantID string, quantity int) error {
	v, err := r.FindVariantByID(ctx, variantID)
	if err != nil || v.ReservedQuantity < quantity {
		return ErrInsufficientStock
	}
	v.ReservedQuantity -= quantity
	return nil
}

func (r *fakeRepository) ConsumeReservedStock(ctx context.Context, variantID string, quantity int) error {
	v, err := r.FindVariantByID(ctx, variantID)
	if err != nil || v.StockQuantity < quantity || v.ReservedQuantity < quantity {
		return ErrInsufficientStock
	}
	v.StockQuantity -= quantity
	v.ReservedQuantity -= quantity
	return nil
}

func (r *fakeRepository) DeleteVariant(ctx context.Context, id string) error {
	v, ok := r.variants[id]
	if !ok {
		return ErrVariantNotFound
	}
	v.Active = false
	return nil
}

func (r *fakeRepository) CreateProductImage(ctx context.Context, image *ProductImage) error {
	if image.ID == "" {
		image.ID = "img-" + image.ImageType + "-" + image.ObjectKey
	}
	for _, existing := range r.images {
		if existing.ObjectKey == image.ObjectKey {
			return ErrDuplicateImageObject
		}
	}
	r.images[image.ID] = image
	return nil
}

func (r *fakeRepository) FindProductImageByID(ctx context.Context, id string) (*ProductImage, error) {
	image, ok := r.images[id]
	if !ok {
		return nil, ErrProductImageNotFound
	}
	return image, nil
}

func (r *fakeRepository) ListProductImagesByProduct(ctx context.Context, productID string) ([]ProductImage, error) {
	var images []ProductImage
	for _, image := range r.images {
		if image.ProductID == productID {
			images = append(images, *image)
		}
	}
	return images, nil
}

func (r *fakeRepository) UpdateProductImage(ctx context.Context, image *ProductImage) error {
	for _, existing := range r.images {
		if existing.ID != image.ID && existing.ObjectKey == image.ObjectKey {
			return ErrDuplicateImageObject
		}
	}
	r.images[image.ID] = image
	return nil
}

func (r *fakeRepository) DeleteProductImage(ctx context.Context, id string) error {
	if _, ok := r.images[id]; !ok {
		return ErrProductImageNotFound
	}
	delete(r.images, id)
	return nil
}

func (r *fakeRepository) UnsetPrimaryProductImages(ctx context.Context, productID string, exceptImageID string) error {
	for _, image := range r.images {
		if image.ProductID == productID && image.ID != exceptImageID {
			image.IsPrimary = false
		}
	}
	return nil
}

func (r *fakeRepository) populateProductRelations(p *Product) {
	var pVariants []ProductVariant
	for _, v := range r.variants {
		if v.ProductID == p.ID {
			pVariants = append(pVariants, *v)
		}
	}
	p.Variants = pVariants

	var pImages []ProductImage
	for _, image := range r.images {
		if image.ProductID == p.ID {
			pImages = append(pImages, *image)
		}
	}
	p.Images = pImages
}

func intPtr(v int) *int {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

func stringPtr(v string) *string {
	return &v
}

type fakeImageSigner struct{}

func (s fakeImageSigner) PresignImageUpload(ctx context.Context, objectKey string, contentType string, contentLength int64) (string, string, time.Time, error) {
	return "https://upload.example.com/" + objectKey, "https://cdn.example.com/" + objectKey, time.Now().Add(15 * time.Minute), nil
}

func createTestProduct(t *testing.T, svc Service) *ProductResponse {
	t.Helper()
	cat, err := svc.CreateCategory(t.Context(), CreateCategoryRequest{Name: "Gents"})
	if err != nil {
		t.Fatalf("unexpected category error: %v", err)
	}
	product, err := svc.CreateProduct(t.Context(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Classic Black T-Shirt",
		BasePrice:  intPtr(550),
	})
	if err != nil {
		t.Fatalf("unexpected product error: %v", err)
	}
	return product
}

// --- Tests ---

func TestCreateCategorySlugification(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	// Test slug auto-generation from name
	resp, err := svc.CreateCategory(context.Background(), CreateCategoryRequest{
		Name: "T-Shirts & Tops",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Slug != "t-shirts-tops" {
		t.Errorf("expected slug 't-shirts-tops', got '%s'", resp.Slug)
	}
}

func TestDeleteCategorySoftDeletesWithProducts(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	// Create Category
	cat, err := svc.CreateCategory(context.Background(), CreateCategoryRequest{
		Name: "Gents",
		Slug: "gents",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Create Product inside category
	_, err = svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID:  cat.ID,
		Name:        "Classic Black T-Shirt",
		Slug:        "classic-black",
		BasePrice:   intPtr(550),
		Description: "A classic black tee",
	})
	if err != nil {
		t.Fatalf("unexpected error creating product: %v", err)
	}

	err = svc.DeleteCategory(context.Background(), cat.ID)
	if err != nil {
		t.Fatalf("unexpected error deleting category: %v", err)
	}

	stored := repo.categories[cat.ID]
	if stored.Status != CategoryStatusInactive {
		t.Errorf("expected category status inactive, got %s", stored.Status)
	}
	if stored.DeletedAt == nil {
		t.Error("expected category deleted_at to be set")
	}

	_, err = svc.GetCategory(context.Background(), cat.ID)
	if !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("expected ErrCategoryNotFound after soft delete, got %v", err)
	}
}

func TestCreateProductInvalidPrice(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	cat, _ := svc.CreateCategory(context.Background(), CreateCategoryRequest{
		Name: "Gents",
	})

	_, err := svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Classic Black T-Shirt",
		BasePrice:  intPtr(-100),
	})

	if !errors.Is(err, ErrInvalidPrice) {
		t.Errorf("expected ErrInvalidPrice, got %v", err)
	}
}

func TestVariantPriceResolution(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	cat, _ := svc.CreateCategory(context.Background(), CreateCategoryRequest{Name: "Gents"})
	p, _ := svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Test Tee",
		BasePrice:  intPtr(500),
	})

	// Variant with no price override
	v1, err := svc.CreateVariant(context.Background(), p.ID, CreateVariantRequest{
		Size:      "L",
		ColorName: "Black",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v1.ResolvedPrice != 500 {
		t.Errorf("expected resolved price 500, got %d", v1.ResolvedPrice)
	}

	// Variant with price override
	v2, err := svc.CreateVariant(context.Background(), p.ID, CreateVariantRequest{
		Size:          "XL",
		ColorName:     "Black",
		PriceOverride: OptionalInt{Set: true, Valid: true, Value: 550},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v2.ResolvedPrice != 550 {
		t.Errorf("expected resolved price 550, got %d", v2.ResolvedPrice)
	}
}

func TestUpdateVariantReactivatesSoftDeletedVariant(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)

	cat, _ := svc.CreateCategory(context.Background(), CreateCategoryRequest{Name: "Gents"})
	p, _ := svc.CreateProduct(context.Background(), CreateProductRequest{
		CategoryID: cat.ID,
		Name:       "Test Tee",
		BasePrice:  intPtr(500),
	})
	v, err := svc.CreateVariant(context.Background(), p.ID, CreateVariantRequest{
		Size:      "L",
		ColorName: "Black",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := svc.DeleteVariant(context.Background(), v.ID); err != nil {
		t.Fatalf("unexpected error deleting variant: %v", err)
	}
	if repo.variants[v.ID].Active {
		t.Error("expected variant to be inactive after delete")
	}

	updated, err := svc.UpdateVariant(context.Background(), v.ID, UpdateVariantRequest{
		Active: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("unexpected error reactivating variant: %v", err)
	}
	if !updated.Active {
		t.Error("expected variant response to be active")
	}
}

func TestCreateProductImageMakesFirstImagePrimary(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	product := createTestProduct(t, svc)

	image, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/" + product.ID + "/first.webp",
		URL:       "https://cdn.example.com/products/" + product.ID + "/first.webp",
		ImageType: ProductImageTypeMockup,
	})
	if err != nil {
		t.Fatalf("unexpected image error: %v", err)
	}
	if !image.IsPrimary {
		t.Error("expected first image to become primary automatically")
	}
}

func TestCreateProductImagePrimaryUnsetsPreviousPrimary(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	product := createTestProduct(t, svc)

	first, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/" + product.ID + "/first.webp",
		URL:       "https://cdn.example.com/products/" + product.ID + "/first.webp",
		ImageType: ProductImageTypeMockup,
	})
	if err != nil {
		t.Fatalf("unexpected first image error: %v", err)
	}
	second, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/" + product.ID + "/second.webp",
		URL:       "https://cdn.example.com/products/" + product.ID + "/second.webp",
		ImageType: ProductImageTypeFlatlay,
		IsPrimary: true,
	})
	if err != nil {
		t.Fatalf("unexpected second image error: %v", err)
	}

	if repo.images[first.ID].IsPrimary {
		t.Error("expected first image to no longer be primary")
	}
	if !repo.images[second.ID].IsPrimary {
		t.Error("expected second image to be primary")
	}
}

func TestCreateProductImageRejectsObjectKeyForDifferentProduct(t *testing.T) {
	repo := newFakeRepository()
	svc := NewService(repo)
	product := createTestProduct(t, svc)

	_, err := svc.CreateProductImage(t.Context(), product.ID, CreateProductImageRequest{
		ObjectKey: "products/other-product/image.webp",
		URL:       "https://cdn.example.com/products/other-product/image.webp",
		ImageType: ProductImageTypeMockup,
	})
	if !errors.Is(err, ErrInvalidImageObjectKey) {
		t.Fatalf("expected ErrInvalidImageObjectKey, got %v", err)
	}
}

func TestCreateImageUploadURLValidatesContentTypeAndLength(t *testing.T) {
	repo := newFakeRepository()
	svc := NewServiceWithImageSigner(repo, fakeImageSigner{})
	product := createTestProduct(t, svc)

	resp, err := svc.CreateImageUploadURL(t.Context(), product.ID, CreateImageUploadURLRequest{
		Filename:      "shirt.webp",
		ContentType:   ProductImageContentTypeWebP,
		ContentLength: 128000,
	})
	if err != nil {
		t.Fatalf("unexpected upload url error: %v", err)
	}
	if !strings.HasPrefix(resp.ObjectKey, "products/"+product.ID+"/") {
		t.Fatalf("expected product-scoped object key, got %s", resp.ObjectKey)
	}
	if !strings.HasSuffix(resp.ObjectKey, ".webp") {
		t.Fatalf("expected webp object key, got %s", resp.ObjectKey)
	}

	_, err = svc.CreateImageUploadURL(t.Context(), product.ID, CreateImageUploadURLRequest{
		ContentType:   "image/svg+xml",
		ContentLength: 1000,
	})
	if !errors.Is(err, ErrInvalidImageContentType) {
		t.Fatalf("expected ErrInvalidImageContentType, got %v", err)
	}

	_, err = svc.CreateImageUploadURL(t.Context(), product.ID, CreateImageUploadURLRequest{
		ContentType:   ProductImageContentTypePNG,
		ContentLength: MaxProductImageUploadBytes + 1,
	})
	if !errors.Is(err, ErrInvalidImageContentLength) {
		t.Fatalf("expected ErrInvalidImageContentLength, got %v", err)
	}
}
