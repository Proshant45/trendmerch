package catalog

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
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

	// Products
	CreateProduct(ctx context.Context, p *Product) error
	FindProductByID(ctx context.Context, id string) (*Product, error)
	FindProductBySlug(ctx context.Context, slug string) (*Product, error)
	FindPublicProductBySlug(ctx context.Context, slug string) (*Product, error)
	ListProducts(ctx context.Context, filter ProductFilter) ([]Product, error)
	ListPublicProducts(ctx context.Context, filter PublicProductFilter) (int64, []Product, error)
	UpdateProduct(ctx context.Context, p *Product) error
	DeleteProduct(ctx context.Context, id string) error

	// Variants
	CreateVariant(ctx context.Context, v *ProductVariant) error
	FindVariantByID(ctx context.Context, id string) (*ProductVariant, error)
	ListVariantsByProduct(ctx context.Context, productID string) ([]ProductVariant, error)
	UpdateVariant(ctx context.Context, v *ProductVariant) error
	DeleteVariant(ctx context.Context, id string) error
	ReserveStock(ctx context.Context, variantID string, quantity int) error
	ReleaseStock(ctx context.Context, variantID string, quantity int) error
	ConsumeReservedStock(ctx context.Context, variantID string, quantity int) error

	// Product Images
	CreateProductImage(ctx context.Context, image *ProductImage) error
	FindProductImageByID(ctx context.Context, id string) (*ProductImage, error)
	ListProductImagesByProduct(ctx context.Context, productID string) ([]ProductImage, error)
	UpdateProductImage(ctx context.Context, image *ProductImage) error
	DeleteProductImage(ctx context.Context, id string) error
	UnsetPrimaryProductImages(ctx context.Context, productID string, exceptImageID string) error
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
	if err := r.db.WithContext(ctx).Where("status = ? AND deleted_at IS NULL", CategoryStatusActive).Order("sort_order asc, name asc").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *SQLRepository) UpdateCategory(ctx context.Context, cat *Category) error {
	if err := r.db.WithContext(ctx).Save(cat).Error; err != nil {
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
			"deleted_at": gorm.Expr("now()"),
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
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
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
	return products, nil
}

func (r *SQLRepository) FindPublicProductBySlug(ctx context.Context, slug string) (*Product, error) {
	var p Product
	if err := preloadProductRelations(r.db.WithContext(ctx)).Where("slug = ? AND status = ?", strings.ToLower(strings.TrimSpace(slug)), ProductStatusActive).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *SQLRepository) ListPublicProducts(ctx context.Context, filter PublicProductFilter) (int64, []Product, error) {
	var total int64
	var products []Product

	query := r.db.WithContext(ctx).Model(&Product{}).Where("products.status = ?", ProductStatusActive)

	if filter.CategorySlug != "" {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.slug = ? AND categories.deleted_at IS NULL AND categories.status = ?", filter.CategorySlug, CategoryStatusActive)
	}
	if filter.Featured != nil {
		query = query.Where("products.is_featured = ?", *filter.Featured)
	}
	if filter.Search != "" {
		search := "%" + strings.ToLower(strings.TrimSpace(filter.Search)) + "%"
		query = query.Where("lower(products.name) LIKE ? OR lower(products.description) LIKE ?", search, search)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	order := publicProductSortOrder(filter.Sort)

	offset := (filter.Page - 1) * filter.Limit
	if err := preloadProductRelations(query).
		Order(order).
		Offset(offset).
		Limit(filter.Limit).
		Find(&products).Error; err != nil {
		return 0, nil, err
	}

	return total, products, nil
}

func (r *SQLRepository) UpdateProduct(ctx context.Context, p *Product) error {
	if err := r.db.WithContext(ctx).Save(p).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateSlug
		}
		return err
	}
	return nil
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

func (r *SQLRepository) CreateVariant(ctx context.Context, v *ProductVariant) error {
	if err := r.db.WithContext(ctx).Create(v).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateVariant
		}
		return err
	}
	return nil
}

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

func (r *SQLRepository) ListVariantsByProduct(ctx context.Context, productID string) ([]ProductVariant, error) {
	var variants []ProductVariant
	if err := r.db.WithContext(ctx).Where("product_id = ?", productID).Order("size asc, color_name asc").Find(&variants).Error; err != nil {
		return nil, err
	}
	return variants, nil
}

func (r *SQLRepository) UpdateVariant(ctx context.Context, v *ProductVariant) error {
	if err := r.db.WithContext(ctx).Save(v).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateVariant
		}
		return err
	}
	return nil
}

func (r *SQLRepository) ReserveStock(ctx context.Context, variantID string, quantity int) error {
	result := r.db.WithContext(ctx).
		Model(&ProductVariant{}).
		Where("id = ? AND active = true AND stock_quantity - reserved_quantity >= ?", variantID, quantity).
		UpdateColumn("reserved_quantity", gorm.Expr("reserved_quantity + ?", quantity))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrInsufficientStock
	}
	return nil
}

func (r *SQLRepository) ReleaseStock(ctx context.Context, variantID string, quantity int) error {
	result := r.db.WithContext(ctx).
		Model(&ProductVariant{}).
		Where("id = ? AND reserved_quantity >= ?", variantID, quantity).
		UpdateColumn("reserved_quantity", gorm.Expr("reserved_quantity - ?", quantity))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrInsufficientStock
	}
	return nil
}

func (r *SQLRepository) ConsumeReservedStock(ctx context.Context, variantID string, quantity int) error {
	result := r.db.WithContext(ctx).
		Model(&ProductVariant{}).
		Where("id = ? AND stock_quantity >= ? AND reserved_quantity >= ?", variantID, quantity, quantity).
		Updates(map[string]any{
			"stock_quantity":    gorm.Expr("stock_quantity - ?", quantity),
			"reserved_quantity": gorm.Expr("reserved_quantity - ?", quantity),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrInsufficientStock
	}
	return nil
}

func (r *SQLRepository) DeleteVariant(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Model(&ProductVariant{}).Where("id = ?", id).Update("active", false)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrVariantNotFound
	}
	return nil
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
	if err := r.db.WithContext(ctx).Save(image).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateImageObject
		}
		return err
	}
	return nil
}

func (r *SQLRepository) DeleteProductImage(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&ProductImage{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrProductImageNotFound
	}
	return nil
}

func (r *SQLRepository) UnsetPrimaryProductImages(ctx context.Context, productID string, exceptImageID string) error {
	query := r.db.WithContext(ctx).Model(&ProductImage{}).Where("product_id = ? AND is_primary = true", productID)
	if exceptImageID != "" {
		query = query.Where("id != ?", exceptImageID)
	}
	return query.Updates(map[string]any{
		"is_primary": false,
		"updated_at": gorm.Expr("now()"),
	}).Error
}

func publicProductSortOrder(sort string) string {
	sortOrders := map[string]string{
		PublicProductSortNameAsc:   "products.name asc",
		PublicProductSortNameDesc:  "products.name desc",
		PublicProductSortPriceAsc:  "products.base_price asc",
		PublicProductSortPriceDesc: "products.base_price desc",
	}
	if order, ok := sortOrders[sort]; ok {
		return order
	}
	return "products.created_at desc"
}

func preloadProductRelations(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Variants").
		Preload("Images", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("sort_order asc, created_at asc")
		})
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
