package catalog

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
)

type fakeRepository struct {
	categories map[string]*Category
	products   map[string]*Product
	variants   map[string]*ProductVariant
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		categories: make(map[string]*Category),
		products:   make(map[string]*Product),
		variants:   make(map[string]*ProductVariant),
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
	// populate variants
	var pVariants []ProductVariant
	for _, v := range r.variants {
		if v.ProductID == p.ID {
			pVariants = append(pVariants, *v)
		}
	}
	p.Variants = pVariants
	return p, nil
}

func (r *fakeRepository) FindProductBySlug(ctx context.Context, slug string) (*Product, error) {
	for _, p := range r.products {
		if p.Slug == slug && p.Status != ProductStatusArchived {
			// populate variants
			var pVariants []ProductVariant
			for _, v := range r.variants {
				if v.ProductID == p.ID {
					pVariants = append(pVariants, *v)
				}
			}
			p.Variants = pVariants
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
		// populate variants
		var pVariants []ProductVariant
		for _, v := range r.variants {
			if v.ProductID == p.ID {
				pVariants = append(pVariants, *v)
			}
		}
		p.Variants = pVariants
		prods = append(prods, *p)
	}
	return prods, nil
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

func (r *fakeRepository) DeleteVariant(ctx context.Context, id string) error {
	v, ok := r.variants[id]
	if !ok {
		return ErrVariantNotFound
	}
	v.Active = false
	return nil
}

func intPtr(v int) *int {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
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
