package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"trendmerch-api/internal/inventory"
)

type Repository interface {
	DB() *gorm.DB
	WithTx(tx *gorm.DB) Repository

	// Categories
	CreateCategory(ctx context.Context, cat *Category) error
	FindCategoryByID(ctx context.Context, id string) (*Category, error)
	FindCategoryBySlug(ctx context.Context, slug string) (*Category, error)
	ListCategories(ctx context.Context) ([]Category, error)
	ListPublicCategories(ctx context.Context) ([]Category, error)
	UpdateCategory(ctx context.Context, cat *Category) error
	DeleteCategory(ctx context.Context, id string) error
	HasProducts(ctx context.Context, categoryID string) (bool, error)

	// Homepage hero slides
	CreateHeroSlide(ctx context.Context, slide *HeroSlide) error
	FindHeroSlideByID(ctx context.Context, id string) (*HeroSlide, error)
	ListHeroSlides(ctx context.Context) ([]HeroSlide, error)
	ListPublicHeroSlides(ctx context.Context) ([]HeroSlide, error)
	UpdateHeroSlide(ctx context.Context, slide *HeroSlide) error
	ArchiveHeroSlide(ctx context.Context, slide *HeroSlide) error

	// Storefront collections and homepage sections
	CreateStorefrontCollection(ctx context.Context, collection *StorefrontCollection, section *HomepageSection) error
	FindStorefrontCollectionByID(ctx context.Context, id string) (*StorefrontCollection, error)
	FindPublicStorefrontCollectionBySlug(ctx context.Context, slug string, at time.Time) (*StorefrontCollection, error)
	ListStorefrontCollections(ctx context.Context) ([]StorefrontCollection, error)
	UpdateStorefrontCollection(ctx context.Context, collection *StorefrontCollection) error
	ArchiveStorefrontCollection(ctx context.Context, collectionID string) error
	ReplaceStorefrontCollectionProducts(ctx context.Context, collectionID string, products []StorefrontCollectionProduct) error
	ListHomepageSections(ctx context.Context) ([]HomepageSection, error)
	UpdateHomepageSection(ctx context.Context, section *HomepageSection) error
	ReorderHomepageSections(ctx context.Context, sectionIDs []string) error

	// Products
	CreateProduct(ctx context.Context, p *Product) error
	FindProductByID(ctx context.Context, id string) (*Product, error)
	FindProductBySlug(ctx context.Context, slug string) (*Product, error)
	FindPublicProductBySlug(ctx context.Context, slug string) (*Product, error)
	ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error)
	ListPublicProducts(ctx context.Context, filter PublicProductFilter) (int64, []Product, error)
	ListPublicProductsByIDs(ctx context.Context, ids []string) ([]Product, error)
	UpdateProduct(ctx context.Context, p *Product) error
	SetProductSellingMode(ctx context.Context, productID, mode string) error
	DeleteProduct(ctx context.Context, id string) error
	ReplaceProductContentSections(ctx context.Context, productID string, sections []ProductContentSection) error
	CreateProductContentSection(ctx context.Context, section *ProductContentSection) error
	FindProductContentSectionByID(ctx context.Context, id string) (*ProductContentSection, error)
	ListProductContentSections(ctx context.Context, productID string) ([]ProductContentSection, error)
	UpdateProductContentSection(ctx context.Context, section *ProductContentSection) error
	ReorderProductContentSections(ctx context.Context, productID string, sectionIDs []string) error
	DeleteProductContentSection(ctx context.Context, id string) error
	CreateProductSpecification(ctx context.Context, specification *ProductSpecification) error
	FindProductSpecificationByID(ctx context.Context, id string) (*ProductSpecification, error)
	ListProductSpecifications(ctx context.Context, productID string) ([]ProductSpecification, error)
	UpdateProductSpecification(ctx context.Context, specification *ProductSpecification) error
	ReorderProductSpecifications(ctx context.Context, productID string, specificationIDs []string) error
	DeleteProductSpecification(ctx context.Context, id string) error
	CreateProductSale(ctx context.Context, sale *ProductSale) error
	FindProductSaleByID(ctx context.Context, id string) (*ProductSale, error)
	ListProductSales(ctx context.Context, productID string) ([]ProductSale, error)
	UpdateProductSale(ctx context.Context, sale *ProductSale) error
	DeleteProductSale(ctx context.Context, id string) error

	// Variants
	FindVariantByID(ctx context.Context, id string) (*ProductVariant, error)
	VariantIsSellable(ctx context.Context, id string) (bool, error)
	ListVariantsByProduct(ctx context.Context, productID string) ([]ProductVariant, error)
	UpdateVariant(ctx context.Context, v *ProductVariant) error
	UpdateProductVariantsShippingWeight(ctx context.Context, productID string, weight int) error
	ConfigureProductOptions(ctx context.Context, productID string, options []ProductOption, combinations []VariantCombination, requireUnusedVariants bool) ([]ProductOption, []ProductVariant, error)
	ListProductOptions(ctx context.Context, productID string) ([]ProductOption, error)
	ProductVariantsAreUsed(ctx context.Context, productID string) (bool, error)

	// Product Images
	CreateProductImage(ctx context.Context, image *ProductImage) error
	CreateProductImageReplacingPrimary(ctx context.Context, image *ProductImage) error
	FindProductImageByID(ctx context.Context, id string) (*ProductImage, error)
	ListProductImagesByProduct(ctx context.Context, productID string) ([]ProductImage, error)
	UpdateProductImage(ctx context.Context, image *ProductImage) error
	UpdateProductImageReplacingPrimary(ctx context.Context, image *ProductImage) error
	DeleteProductImage(ctx context.Context, id string) error
}

type SQLRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) DB() *gorm.DB {
	return r.db
}

func (r *SQLRepository) WithTx(tx *gorm.DB) Repository {
	return &SQLRepository{db: tx}
}

func (r *SQLRepository) ReplaceProductContentSections(ctx context.Context, productID string, sections []ProductContentSection) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("product_id = ?", productID).Delete(&ProductContentSection{}).Error; err != nil {
			return err
		}
		if len(sections) == 0 {
			return nil
		}
		return tx.Create(&sections).Error
	})
}

func (r *SQLRepository) CreateProductContentSection(ctx context.Context, section *ProductContentSection) error {
	return r.db.WithContext(ctx).Create(section).Error
}

func (r *SQLRepository) FindProductContentSectionByID(ctx context.Context, id string) (*ProductContentSection, error) {
	var section ProductContentSection
	if err := r.db.WithContext(ctx).First(&section, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductContentSectionNotFound
		}
		return nil, err
	}
	return &section, nil
}

func (r *SQLRepository) ListProductContentSections(ctx context.Context, productID string) ([]ProductContentSection, error) {
	var sections []ProductContentSection
	err := r.db.WithContext(ctx).Where("product_id = ?", productID).Order("sort_order asc, created_at asc").Find(&sections).Error
	return sections, err
}

func (r *SQLRepository) UpdateProductContentSection(ctx context.Context, section *ProductContentSection) error {
	return r.db.WithContext(ctx).Save(section).Error
}

func (r *SQLRepository) ReorderProductContentSections(ctx context.Context, productID string, sectionIDs []string) error {
	db := r.db.WithContext(ctx)
	var count, total int64
	if len(sectionIDs) > 0 {
		if err := db.Model(&ProductContentSection{}).Where("product_id = ? AND id IN ?", productID, sectionIDs).Count(&count).Error; err != nil {
			return err
		}
	}
	if err := db.Model(&ProductContentSection{}).Where("product_id = ?", productID).Count(&total).Error; err != nil {
		return err
	}
	if count != int64(len(sectionIDs)) || total != int64(len(sectionIDs)) {
		return ErrInvalidProductContent
	}
	for index, id := range sectionIDs {
		if err := db.Model(&ProductContentSection{}).Where("id = ? AND product_id = ?", id, productID).Update("sort_order", index).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *SQLRepository) DeleteProductContentSection(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&ProductContentSection{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrProductContentSectionNotFound
	}
	return nil
}

func (r *SQLRepository) CreateProductSale(ctx context.Context, sale *ProductSale) error {
	err := r.db.WithContext(ctx).Create(sale).Error
	if isExclusionViolation(err) {
		return ErrOverlappingProductSale
	}
	return err
}

func (r *SQLRepository) FindProductSaleByID(ctx context.Context, id string) (*ProductSale, error) {
	var sale ProductSale
	if err := r.db.WithContext(ctx).First(&sale, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductSaleNotFound
		}
		return nil, err
	}
	return &sale, nil
}

func (r *SQLRepository) ListProductSales(ctx context.Context, productID string) ([]ProductSale, error) {
	var sales []ProductSale
	err := r.db.WithContext(ctx).Where("product_id = ?", productID).Order("starts_at desc, created_at desc").Find(&sales).Error
	return sales, err
}

func (r *SQLRepository) UpdateProductSale(ctx context.Context, sale *ProductSale) error {
	err := r.db.WithContext(ctx).Save(sale).Error
	if isExclusionViolation(err) {
		return ErrOverlappingProductSale
	}
	return err
}

func (r *SQLRepository) DeleteProductSale(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&ProductSale{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrProductSaleNotFound
	}
	return nil
}

// --- Categories ---

func (r *SQLRepository) CreateCategory(ctx context.Context, cat *Category) error {
	if err := r.db.WithContext(ctx).Create(cat).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateSlug
		}
		return err
	}
	return nil
}

func (r *SQLRepository) CreateHeroSlide(ctx context.Context, slide *HeroSlide) error {
	return r.db.WithContext(ctx).Create(slide).Error
}

func (r *SQLRepository) FindHeroSlideByID(ctx context.Context, id string) (*HeroSlide, error) {
	var slide HeroSlide
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&slide).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrHeroSlideNotFound
		}
		return nil, err
	}
	return &slide, nil
}

func (r *SQLRepository) ListHeroSlides(ctx context.Context) ([]HeroSlide, error) {
	var slides []HeroSlide
	err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("sort_order ASC, created_at ASC").Find(&slides).Error
	return slides, err
}

func (r *SQLRepository) ListPublicHeroSlides(ctx context.Context) ([]HeroSlide, error) {
	var slides []HeroSlide
	err := r.db.WithContext(ctx).Where("deleted_at IS NULL AND status = ?", HeroSlideStatusActive).Order("sort_order ASC, created_at ASC").Find(&slides).Error
	return slides, err
}

func (r *SQLRepository) UpdateHeroSlide(ctx context.Context, slide *HeroSlide) error {
	return r.db.WithContext(ctx).Save(slide).Error
}

func (r *SQLRepository) ArchiveHeroSlide(ctx context.Context, slide *HeroSlide) error {
	return r.db.WithContext(ctx).Save(slide).Error
}

func (r *SQLRepository) FindCategoryByID(ctx context.Context, id string) (*Category, error) {
	var cat Category
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&cat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return &cat, nil
}

func (r *SQLRepository) FindCategoryBySlug(ctx context.Context, slug string) (*Category, error) {
	var cat Category
	if err := r.db.WithContext(ctx).Where("slug = ? AND deleted_at IS NULL", strings.ToLower(strings.TrimSpace(slug))).First(&cat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}
	return &cat, nil
}

func (r *SQLRepository) ListCategories(ctx context.Context) ([]Category, error) {
	var categories []Category
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("sort_order asc, name asc").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *SQLRepository) ListPublicCategories(ctx context.Context) ([]Category, error) {
	var categories []Category
	query := `WITH RECURSIVE visible_categories AS (
		SELECT * FROM categories WHERE parent_category_id IS NULL AND status = ? AND deleted_at IS NULL
		UNION ALL
		SELECT child.* FROM categories child
		JOIN visible_categories parent ON parent.id = child.parent_category_id
		WHERE child.status = ? AND child.deleted_at IS NULL
	) SELECT * FROM visible_categories ORDER BY sort_order ASC, name ASC`
	if err := r.db.WithContext(ctx).Raw(query, CategoryStatusActive, CategoryStatusActive).Scan(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *SQLRepository) UpdateCategory(ctx context.Context, cat *Category) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Category moves share one small tree-wide lock. Rechecking after acquiring it
		// prevents two concurrent, individually valid moves from creating a cycle.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('catalog-category-tree'))").Error; err != nil {
			return err
		}
		if cat.ParentCategoryID != nil {
			var createsCycle bool
			const cycleQuery = `WITH RECURSIVE ancestors AS (
				SELECT id,parent_category_id FROM categories WHERE id=? AND deleted_at IS NULL
				UNION ALL
				SELECT parent.id,parent.parent_category_id FROM categories parent
				JOIN ancestors child ON parent.id=child.parent_category_id
				WHERE parent.deleted_at IS NULL
			) SELECT EXISTS(SELECT 1 FROM ancestors WHERE id=?)`
			if err := tx.Raw(cycleQuery, *cat.ParentCategoryID, cat.ID).Scan(&createsCycle).Error; err != nil {
				return err
			}
			if createsCycle {
				return ErrCategoryCycle
			}
		}
		return tx.Save(cat).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateSlug
		}
		return err
	}
	return nil
}

func (r *SQLRepository) DeleteCategory(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).
		Model(&Category{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{
			"status":     CategoryStatusInactive,
			"updated_at": gorm.Expr("now()"),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

func (r *SQLRepository) HasProducts(ctx context.Context, categoryID string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&Product{}).Where("category_id = ? AND status != ?", categoryID, ProductStatusArchived).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// --- Products ---

func (r *SQLRepository) CreateProduct(ctx context.Context, p *Product) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		variant := ProductVariant{
			ID: newUUID(), ProductID: p.ID, SKU: p.ProductCode + "-0001",
			CombinationKey: "default", Active: true,
		}
		if err := tx.Create(&variant).Error; err != nil {
			return err
		}
		p.Variants = []ProductVariant{variant}
		return nil
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateSlug
		}
		return err
	}
	return nil
}

func (r *SQLRepository) FindProductByID(ctx context.Context, id string) (*Product, error) {
	var p Product
	if err := preloadProductRelations(r.db.WithContext(ctx)).Where("id = ? AND status != ?", id, ProductStatusArchived).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	products := []Product{p}
	if err := hydrateInventoryBalances(r.db.WithContext(ctx), products); err != nil {
		return nil, err
	}
	p = products[0]
	return &p, nil
}

func (r *SQLRepository) FindProductBySlug(ctx context.Context, slug string) (*Product, error) {
	var p Product
	if err := preloadProductRelations(r.db.WithContext(ctx)).Where("slug = ? AND status != ?", strings.ToLower(strings.TrimSpace(slug)), ProductStatusArchived).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	products := []Product{p}
	if err := hydrateInventoryBalances(r.db.WithContext(ctx), products); err != nil {
		return nil, err
	}
	p = products[0]
	return &p, nil
}

func (r *SQLRepository) ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error) {
	var products []Product
	query := preloadProductRelations(r.db.WithContext(ctx)).Where("status != ?", ProductStatusArchived)

	if filter.CategoryID != "" {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	if err := query.Order("created_at desc").Find(&products).Error; err != nil {
		return nil, err
	}
	if err := hydrateInventoryBalances(r.db.WithContext(ctx), products); err != nil {
		return nil, err
	}
	return products, nil
}

func (r *SQLRepository) FindPublicProductBySlug(ctx context.Context, slug string) (*Product, error) {
	var p Product
	visibleCategories := `WITH RECURSIVE visible AS (
		SELECT id FROM categories WHERE parent_category_id IS NULL AND status='active' AND deleted_at IS NULL
		UNION ALL SELECT child.id FROM categories child JOIN visible parent ON parent.id=child.parent_category_id
		WHERE child.status='active' AND child.deleted_at IS NULL
	) SELECT id FROM visible`
	if err := preloadProductRelations(r.db.WithContext(ctx)).Where("slug = ? AND status = ? AND category_id IN ("+visibleCategories+") AND EXISTS (SELECT 1 FROM product_images pi WHERE pi.product_id=products.id AND pi.is_primary=true AND pi.deleted_at IS NULL) AND EXISTS (SELECT 1 FROM product_variants pv WHERE pv.product_id=products.id AND pv.active=true)", strings.ToLower(strings.TrimSpace(slug)), ProductStatusActive).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	products := []Product{p}
	if err := hydrateInventoryBalances(r.db.WithContext(ctx), products); err != nil {
		return nil, err
	}
	if err := hydratePublicProductCategories(r.db.WithContext(ctx), products); err != nil {
		return nil, err
	}
	p = products[0]
	return &p, nil
}

func (r *SQLRepository) ListPublicProducts(ctx context.Context, filter PublicProductFilter) (int64, []Product, error) {
	var total int64
	var products []Product

	visibleCategories := `WITH RECURSIVE visible AS (
		SELECT id,parent_category_id,slug FROM categories WHERE parent_category_id IS NULL AND status='active' AND deleted_at IS NULL
		UNION ALL SELECT child.id,child.parent_category_id,child.slug FROM categories child JOIN visible parent ON parent.id=child.parent_category_id
		WHERE child.status='active' AND child.deleted_at IS NULL
	) SELECT id FROM visible`
	query := r.db.WithContext(ctx).Model(&Product{}).Where("products.status = ? AND products.category_id IN ("+visibleCategories+") AND EXISTS (SELECT 1 FROM product_images pi WHERE pi.product_id=products.id AND pi.is_primary=true AND pi.deleted_at IS NULL) AND EXISTS (SELECT 1 FROM product_variants pv WHERE pv.product_id=products.id AND pv.active=true)", ProductStatusActive)
	if filter.SellingMode == PublicProductSellingModeReadyStock {
		query = query.Where("products.selling_mode = 'ready_stock'")
	}

	if filter.CategorySlug != "" {
		descendants := `WITH RECURSIVE visible AS (
			SELECT id,parent_category_id,slug FROM categories WHERE parent_category_id IS NULL AND status='active' AND deleted_at IS NULL
			UNION ALL SELECT child.id,child.parent_category_id,child.slug FROM categories child JOIN visible parent ON parent.id=child.parent_category_id
			WHERE child.status='active' AND child.deleted_at IS NULL
		), selected AS (
			SELECT id FROM visible WHERE slug=?
			UNION ALL SELECT child.id FROM visible child JOIN selected parent ON child.parent_category_id=parent.id
		) SELECT id FROM selected`
		query = query.Where("products.category_id IN ("+descendants+")", filter.CategorySlug)
	}
	if filter.Featured != nil {
		query = query.Where("products.is_featured = ?", *filter.Featured)
	}
	if filter.Search != "" {
		normalized := strings.ToLower(strings.Join(strings.Fields(filter.Search), " "))
		search := "%" + normalized + "%"
		query = query.Where(`lower(products.name) LIKE ? OR lower(COALESCE(products.product_code,'')) LIKE ? OR lower(COALESCE(products.description,'')) LIKE ? OR similarity(lower(products.name), ?) >= 0.2 OR EXISTS (SELECT 1 FROM categories search_category WHERE search_category.id=products.category_id AND (lower(search_category.name) LIKE ? OR similarity(lower(search_category.name), ?) >= 0.2)) OR EXISTS (SELECT 1 FROM storefront_collection_products scp JOIN storefront_collections sc ON sc.id=scp.collection_id WHERE scp.product_id=products.id AND sc.status='active' AND (lower(sc.name) LIKE ? OR lower(sc.description) LIKE ? OR similarity(lower(sc.name), ?) >= 0.2))`, search, search, search, normalized, search, normalized, search, search, normalized)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	order := publicProductSortOrder(filter.Sort)
	if filter.Sort == PublicProductSortRelevance && filter.Search != "" {
		normalized := strings.ToLower(strings.Join(strings.Fields(filter.Search), " "))
		query = query.Order(clause.Expr{SQL: `CASE WHEN lower(products.name)=? THEN 0 WHEN lower(products.name) LIKE ? THEN 1 WHEN lower(COALESCE(products.product_code,''))=? THEN 2 ELSE 3 END`, Vars: []any{normalized, normalized + "%", normalized}})
		query = query.Order(clause.Expr{SQL: `similarity(lower(products.name), ?) DESC`, Vars: []any{normalized}})
	} else {
		query = query.Order(order)
	}

	offset := (filter.Page - 1) * filter.Limit
	if err := preloadProductRelations(query).
		Offset(offset).
		Limit(filter.Limit).
		Find(&products).Error; err != nil {
		return 0, nil, err
	}
	if err := hydrateInventoryBalances(r.db.WithContext(ctx), products); err != nil {
		return 0, nil, err
	}
	if err := hydratePublicProductCategories(r.db.WithContext(ctx), products); err != nil {
		return 0, nil, err
	}

	return total, products, nil
}

func hydratePublicProductCategories(db *gorm.DB, products []Product) error {
	if len(products) == 0 {
		return nil
	}

	var categories []Category
	const query = `WITH RECURSIVE visible_categories AS (
		SELECT * FROM categories WHERE parent_category_id IS NULL AND status = ? AND deleted_at IS NULL
		UNION ALL
		SELECT child.* FROM categories child
		JOIN visible_categories parent ON parent.id = child.parent_category_id
		WHERE child.status = ? AND child.deleted_at IS NULL
	) SELECT * FROM visible_categories`
	if err := db.Raw(query, CategoryStatusActive, CategoryStatusActive).Scan(&categories).Error; err != nil {
		return err
	}

	byID := make(map[string]Category, len(categories))
	for i := range categories {
		byID[categories[i].ID] = categories[i]
	}
	for i := range products {
		category, ok := byID[products[i].CategoryID]
		if !ok {
			continue
		}
		products[i].Category = &category
		var reversed []Category
		parentID := category.ParentCategoryID
		for parentID != nil {
			parent, found := byID[*parentID]
			if !found {
				break
			}
			reversed = append(reversed, parent)
			parentID = parent.ParentCategoryID
		}
		for j := len(reversed) - 1; j >= 0; j-- {
			products[i].CategoryAncestors = append(products[i].CategoryAncestors, reversed[j])
		}
	}
	return nil
}

func hydrateInventoryBalances(db *gorm.DB, products []Product) error {
	variantIDs := make([]string, 0)
	for i := range products {
		for j := range products[i].Variants {
			variantIDs = append(variantIDs, products[i].Variants[j].ID)
		}
	}
	if len(variantIDs) == 0 {
		return nil
	}
	type balance struct {
		VariantID string
		Available int
	}
	var balances []balance
	if err := db.Table("inventory_balances").Select("variant_id,GREATEST(0,on_hand_quantity-reserved_quantity) AS available").Where("variant_id IN ? AND location_id = ?", variantIDs, inventory.DefaultLocationID).Scan(&balances).Error; err != nil {
		return err
	}
	byVariant := make(map[string]balance, len(balances))
	for _, item := range balances {
		byVariant[item.VariantID] = item
	}
	for i := range products {
		for j := range products[i].Variants {
			item := byVariant[products[i].Variants[j].ID]
			products[i].Variants[j].AvailableStock = item.Available
		}
	}
	return nil
}

func (r *SQLRepository) UpdateProduct(ctx context.Context, p *Product) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if p.Status == ProductStatusActive {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('catalog-category-tree'))").Error; err != nil {
				return err
			}
		}
		var current Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, "id = ?", p.ID).Error; err != nil {
			return err
		}
		if p.Status == ProductStatusActive {
			var activatable bool
			const query = `SELECT
				EXISTS(WITH RECURSIVE ancestors AS (
					SELECT id,parent_category_id,status,deleted_at FROM categories WHERE id=?
					UNION ALL SELECT parent.id,parent.parent_category_id,parent.status,parent.deleted_at
					FROM categories parent JOIN ancestors child ON parent.id=child.parent_category_id
				) SELECT 1 FROM ancestors HAVING bool_and(status='active' AND deleted_at IS NULL))
				AND EXISTS(SELECT 1 FROM product_images WHERE product_id=? AND is_primary=true AND deleted_at IS NULL)
				AND EXISTS(SELECT 1 FROM product_variants WHERE product_id=? AND active=true)`
			if err := tx.Raw(query, p.CategoryID, p.ID, p.ID).Scan(&activatable).Error; err != nil {
				return err
			}
			if !activatable {
				return ErrProductNotActivatable
			}
		}
		return tx.Save(p).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateSlug
		}
		return err
	}
	return nil
}

func (r *SQLRepository) SetProductSellingMode(ctx context.Context, productID, mode string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, "id = ? AND status != ?", productID, ProductStatusArchived).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductNotFound
			}
			return err
		}
		var committed bool
		if err := tx.Raw(`SELECT EXISTS(
			SELECT 1 FROM drops d
			JOIN drop_term_versions dtv ON dtv.drop_id=d.id AND dtv.version=d.active_terms_version
			JOIN drop_term_products dtp ON dtp.term_version_id=dtv.id
			WHERE dtp.product_id=? AND d.status IN ('scheduled','live')
		)`, productID).Scan(&committed).Error; err != nil {
			return err
		}
		if committed {
			return ErrDropCatalogCommitted
		}
		if mode == "ready_stock" {
			if product.Status != ProductStatusActive {
				return ErrProductNotActivatable
			}
			var available int
			if err := tx.Raw(`SELECT COALESCE(SUM(GREATEST(0,ib.on_hand_quantity-ib.reserved_quantity)),0)
				FROM inventory_balances ib JOIN product_variants pv ON pv.id=ib.variant_id
				WHERE pv.product_id=? AND pv.active=true AND ib.location_id=?`, productID, inventory.DefaultLocationID).Scan(&available).Error; err != nil {
				return err
			}
			if available <= 0 {
				return ErrReadyStockUnavailable
			}
		}
		return tx.Model(&Product{}).Where("id = ?", productID).Updates(map[string]any{
			"selling_mode": mode,
			"updated_at":   time.Now().UTC(),
		}).Error
	})
}

func (r *SQLRepository) DeleteProduct(ctx context.Context, id string) error {
	// Soft delete / Archive
	result := r.db.WithContext(ctx).Model(&Product{}).Where("id = ?", id).Update("status", ProductStatusArchived)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrProductNotFound
	}
	return nil
}

// --- Variants ---

func (r *SQLRepository) FindVariantByID(ctx context.Context, id string) (*ProductVariant, error) {
	var v ProductVariant
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVariantNotFound
		}
		return nil, err
	}
	return &v, nil
}

func (r *SQLRepository) VariantIsSellable(ctx context.Context, id string) (bool, error) {
	const query = `SELECT EXISTS(
		WITH RECURSIVE visible AS (
			SELECT id FROM categories WHERE parent_category_id IS NULL AND status='active' AND deleted_at IS NULL
			UNION ALL SELECT child.id FROM categories child JOIN visible parent ON parent.id=child.parent_category_id
			WHERE child.status='active' AND child.deleted_at IS NULL
		)
		SELECT 1 FROM product_variants variant JOIN products product ON product.id=variant.product_id
		WHERE variant.id=? AND variant.active=true AND product.status='active' AND product.selling_mode='ready_stock'
		AND product.category_id IN (SELECT id FROM visible)
	)`
	var sellable bool
	if err := r.db.WithContext(ctx).Raw(query, id).Scan(&sellable).Error; err != nil {
		return false, err
	}
	return sellable, nil
}

func (r *SQLRepository) ListVariantsByProduct(ctx context.Context, productID string) ([]ProductVariant, error) {
	var variants []ProductVariant
	if err := r.db.WithContext(ctx).Where("product_id = ?", productID).Order("combination_key asc, sku asc").Find(&variants).Error; err != nil {
		return nil, err
	}
	return variants, nil
}

func (r *SQLRepository) UpdateVariant(ctx context.Context, v *ProductVariant) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, "id = ?", v.ProductID).Error; err != nil {
			return err
		}
		var current ProductVariant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, "id = ? AND product_id = ?", v.ID, v.ProductID).Error; err != nil {
			return err
		}
		if product.Status == ProductStatusActive && current.Active && !v.Active {
			var activeOthers int64
			if err := tx.Model(&ProductVariant{}).Where("product_id = ? AND id <> ? AND active = true", v.ProductID, v.ID).Count(&activeOthers).Error; err != nil {
				return err
			}
			if activeOthers == 0 {
				return ErrLastActiveVariant
			}
		}
		return tx.Save(v).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateVariant
		}
		return err
	}
	return nil
}

func (r *SQLRepository) UpdateProductVariantsShippingWeight(ctx context.Context, productID string, weight int) error {
	return r.db.WithContext(ctx).Model(&ProductVariant{}).Where("product_id = ?", productID).Update("shipping_weight_grams", weight).Error
}

func (r *SQLRepository) ConfigureProductOptions(ctx context.Context, productID string, options []ProductOption, combinations []VariantCombination, requireUnusedVariants bool) ([]ProductOption, []ProductVariant, error) {
	var storedOptions []ProductOption
	var storedVariants []ProductVariant
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, "id = ?", productID).Error; err != nil {
			return err
		}
		var lockedVariants []ProductVariant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("product_id = ?", productID).Find(&lockedVariants).Error; err != nil {
			return err
		}
		if requireUnusedVariants {
			used, err := (&SQLRepository{db: tx}).ProductVariantsAreUsed(ctx, productID)
			if err != nil {
				return err
			}
			if used {
				return ErrProductOptionMigrationRequired
			}
		}
		if product.ProductCode == "" {
			product.ProductCode = productCode(product.Name)
			if err := tx.Model(&product).Update("product_code", product.ProductCode).Error; err != nil {
				return err
			}
		}

		optionIDs := make([]string, 0, len(options))
		valueIDs := make([]string, 0)
		for i := range options {
			optionIDs = append(optionIDs, options[i].ID)
			if err := tx.Omit("Values").Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "id"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"name", "presentation_type", "sort_order", "active", "updated_at",
				}),
			}).Create(&options[i]).Error; err != nil {
				return err
			}
			for j := range options[i].Values {
				valueIDs = append(valueIDs, options[i].Values[j].ID)
				if err := tx.Clauses(clause.OnConflict{
					Columns: []clause.Column{{Name: "id"}},
					DoUpdates: clause.AssignmentColumns([]string{
						"label", "swatch_hex", "image_url", "sort_order", "active", "updated_at",
					}),
				}).Create(&options[i].Values[j]).Error; err != nil {
					return err
				}
			}
		}
		optionQuery := tx.Model(&ProductOption{}).Where("product_id = ?", productID)
		if len(optionIDs) > 0 {
			optionQuery = optionQuery.Where("id NOT IN ?", optionIDs)
		}
		if err := optionQuery.Update("active", false).Error; err != nil {
			return err
		}
		valueQuery := tx.Model(&ProductOptionValue{}).Where("product_option_id IN (SELECT id FROM product_options WHERE product_id = ?)", productID)
		if len(valueIDs) > 0 {
			valueQuery = valueQuery.Where("id NOT IN ?", valueIDs)
		}
		if err := valueQuery.Update("active", false).Error; err != nil {
			return err
		}

		var existing []ProductVariant
		if err := tx.Where("product_id = ?", productID).Order("created_at asc").Find(&existing).Error; err != nil {
			return err
		}
		byKey := make(map[string]*ProductVariant, len(existing))
		for i := range existing {
			byKey[existing[i].CombinationKey] = &existing[i]
		}
		if product.Status == ProductStatusActive {
			var activeCount int64
			if err := tx.Model(&ProductVariant{}).Where("product_id = ? AND active = true", productID).Count(&activeCount).Error; err != nil {
				return err
			}
			if activeCount == 0 {
				return ErrLastActiveVariant
			}
		}
		activeKeys := map[string]bool{}
		for index, combination := range combinations {
			activeKeys[combination.Key] = true
			variant := byKey[combination.Key]
			if variant == nil {
				variant = &ProductVariant{ID: newUUID(), ProductID: productID, SKU: fmt.Sprintf("%s-%04d", product.ProductCode, len(existing)+index+1), CombinationKey: combination.Key, Active: true}
				if err := tx.Create(variant).Error; err != nil {
					return err
				}
			} else if !variant.Active {
				variant.Active = true
				if err := tx.Model(variant).Update("active", true).Error; err != nil {
					return err
				}
			}
			if err := tx.Where("variant_id = ?", variant.ID).Delete(&VariantOptionValue{}).Error; err != nil {
				return err
			}
			for _, valueID := range combination.ValueIDs {
				if err := tx.Create(&VariantOptionValue{VariantID: variant.ID, OptionValueID: valueID}).Error; err != nil {
					return err
				}
			}
		}
		for i := range existing {
			if !activeKeys[existing[i].CombinationKey] && existing[i].Active {
				if err := tx.Model(&existing[i]).Update("active", false).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Where("product_id = ? AND active = true", productID).Order("sort_order asc").Preload("Values", "active = true").Find(&storedOptions).Error; err != nil {
			return err
		}
		return tx.Where("product_id = ?", productID).Order("sku asc").Find(&storedVariants).Error
	})
	return storedOptions, storedVariants, err
}

func (r *SQLRepository) ListProductOptions(ctx context.Context, productID string) ([]ProductOption, error) {
	var options []ProductOption
	err := r.db.WithContext(ctx).Where("product_id = ? AND active = true", productID).Order("sort_order asc").Preload("Values", "active = true").Find(&options).Error
	return options, err
}

func (r *SQLRepository) ProductVariantsAreUsed(ctx context.Context, productID string) (bool, error) {
	var used bool
	query := `SELECT EXISTS(
		SELECT 1 FROM order_items oi JOIN product_variants v ON v.id=oi.variant_id WHERE v.product_id=?
		UNION ALL
		SELECT 1 FROM stock_reservations sr JOIN product_variants v ON v.id=sr.variant_id WHERE v.product_id=? AND sr.state='active'
	) AS used`
	if err := r.db.WithContext(ctx).Raw(query, productID, productID).Scan(&used).Error; err != nil {
		return false, err
	}
	return used, nil
}

// --- Product Images ---

func (r *SQLRepository) CreateProductImage(ctx context.Context, image *ProductImage) error {
	if err := r.db.WithContext(ctx).Create(image).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateImageObject
		}
		return err
	}
	return nil
}

func (r *SQLRepository) CreateProductImageReplacingPrimary(ctx context.Context, image *ProductImage) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockProduct(tx, image.ProductID); err != nil {
			return err
		}
		if err := tx.Model(&ProductImage{}).Where("product_id = ? AND is_primary = true", image.ProductID).Update("is_primary", false).Error; err != nil {
			return err
		}
		return tx.Create(image).Error
	})
	if isUniqueViolation(err) {
		return ErrDuplicateImageObject
	}
	return err
}

func (r *SQLRepository) FindProductImageByID(ctx context.Context, id string) (*ProductImage, error) {
	var image ProductImage
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&image).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductImageNotFound
		}
		return nil, err
	}
	return &image, nil
}

func (r *SQLRepository) ListProductImagesByProduct(ctx context.Context, productID string) ([]ProductImage, error) {
	var images []ProductImage
	if err := r.db.WithContext(ctx).Where("product_id = ?", productID).Order("sort_order asc, created_at asc").Find(&images).Error; err != nil {
		return nil, err
	}
	return images, nil
}

func (r *SQLRepository) UpdateProductImage(ctx context.Context, image *ProductImage) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockProduct(tx, image.ProductID); err != nil {
			return err
		}
		var current ProductImage
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, "id = ? AND product_id = ?", image.ID, image.ProductID).Error; err != nil {
			return err
		}
		if current.IsPrimary && !image.IsPrimary {
			var product Product
			if err := tx.First(&product, "id = ?", image.ProductID).Error; err != nil {
				return err
			}
			if product.Status == ProductStatusActive {
				return ErrProductNotActivatable
			}
		}
		return tx.Save(image).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateImageObject
		}
		return err
	}
	return nil
}

func (r *SQLRepository) UpdateProductImageReplacingPrimary(ctx context.Context, image *ProductImage) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockProduct(tx, image.ProductID); err != nil {
			return err
		}
		if err := tx.Model(&ProductImage{}).Where("product_id = ? AND id <> ? AND is_primary = true", image.ProductID, image.ID).Update("is_primary", false).Error; err != nil {
			return err
		}
		return tx.Save(image).Error
	})
	if isUniqueViolation(err) {
		return ErrDuplicateImageObject
	}
	return err
}

func (r *SQLRepository) DeleteProductImage(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var candidate ProductImage
		if err := tx.First(&candidate, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductImageNotFound
			}
			return err
		}
		if err := lockProduct(tx, candidate.ProductID); err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&candidate, "id = ?", id).Error; err != nil {
			return err
		}
		if candidate.IsPrimary {
			var product Product
			if err := tx.First(&product, "id = ?", candidate.ProductID).Error; err != nil {
				return err
			}
			if product.Status == ProductStatusActive {
				return ErrProductNotActivatable
			}
		}
		return tx.Delete(&candidate).Error
	})
}

func lockProduct(tx *gorm.DB, productID string) error {
	var product Product
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&product, "id = ?", productID).Error
}

func publicProductSortOrder(sort string) string {
	const offerPrice = `COALESCE((SELECT MIN(COALESCE(
		(SELECT variant_sale.sale_price FROM product_sales variant_sale
		 WHERE variant_sale.variant_id=pv.id AND variant_sale.active=true
		   AND variant_sale.starts_at<=CURRENT_TIMESTAMP AND variant_sale.ends_at>CURRENT_TIMESTAMP LIMIT 1),
		(SELECT product_sale.sale_price FROM product_sales product_sale
		 WHERE product_sale.product_id=products.id AND product_sale.variant_id IS NULL AND product_sale.active=true
		   AND product_sale.starts_at<=CURRENT_TIMESTAMP AND product_sale.ends_at>CURRENT_TIMESTAMP LIMIT 1),
		pv.price_override, products.base_price))
		FROM product_variants pv WHERE pv.product_id=products.id AND pv.active=true), products.base_price)`
	sortOrders := map[string]string{
		PublicProductSortNameAsc:   "products.name asc",
		PublicProductSortNameDesc:  "products.name desc",
		PublicProductSortPriceAsc:  offerPrice + " asc",
		PublicProductSortPriceDesc: offerPrice + " desc",
	}
	if order, ok := sortOrders[sort]; ok {
		return order
	}
	return "products.created_at desc"
}

func preloadProductRelations(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Variants").
		Preload("Variants.OptionValues").
		Preload("Options", "active = true").
		Preload("Options.Values", "active = true").
		Preload("ContentSections", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order asc, created_at asc") }).
		Preload("Sales").
		Preload("Images", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("sort_order asc, created_at asc")
		})
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isExclusionViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23P01"
}
