package drops

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type Repository interface {
	// Drops
	CreateDrop(ctx context.Context, d *Drop) error
	FindDropByID(ctx context.Context, id string) (*Drop, error)
	ListDrops(ctx context.Context, filter DropFilter) ([]Drop, error)
	UpdateDrop(ctx context.Context, d *Drop) error
	NextDropCode(ctx context.Context) (string, error)

	// Drop Products
	CreateDropProduct(ctx context.Context, dp *DropProduct) error
	FindDropProductByID(ctx context.Context, id string) (*DropProduct, error)
	ListDropProductsByDrop(ctx context.Context, dropID string) ([]DropProduct, error)
	CountDropProductsByDrop(ctx context.Context, dropID string) (int64, error)
	UpdateDropProduct(ctx context.Context, dp *DropProduct) error
	DeleteDropProduct(ctx context.Context, id string) error

	// Drop Variants
	CreateDropVariant(ctx context.Context, dv *DropVariant) error
	FindDropVariantByID(ctx context.Context, id string) (*DropVariant, error)
	FindDropVariantByDropAndVariant(ctx context.Context, dropID, variantID string) (*DropVariant, error)
	ListDropVariantsByDropProduct(ctx context.Context, dropProductID string) ([]DropVariant, error)
	CountDropVariantsByDropProduct(ctx context.Context, dropProductID string) (int64, error)
	UpdateDropVariant(ctx context.Context, dv *DropVariant) error
	DeleteDropVariant(ctx context.Context, id string) error
	HasOverlappingProductWindow(ctx context.Context, productID, excludingDropID string, startsAt, closesAt time.Time) (bool, error)
}

type SQLRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &SQLRepository{db: db}
}

// --- Drops ---

func (r *SQLRepository) CreateDrop(ctx context.Context, d *Drop) error {
	if err := r.db.WithContext(ctx).Create(d).Error; err != nil {
		if isUniqueViolation(err, "code") {
			return ErrDuplicateDropCode
		}
		if isUniqueViolation(err, "slug") {
			return ErrDuplicateDropSlug
		}
		if isUniqueViolation(err, "") {
			return ErrDuplicateDropCode
		}
		return err
	}
	return nil
}

func (r *SQLRepository) FindDropByID(ctx context.Context, id string) (*Drop, error) {
	var d Drop
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&d).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDropNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *SQLRepository) ListDrops(ctx context.Context, filter DropFilter) ([]Drop, error) {
	var drops []Drop
	query := r.db.WithContext(ctx).Model(&Drop{})

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		search := "%" + strings.ToLower(strings.TrimSpace(filter.Search)) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(code) LIKE ?", search, search)
	}

	if err := query.Order("created_at desc").Find(&drops).Error; err != nil {
		return nil, err
	}
	return drops, nil
}

func (r *SQLRepository) UpdateDrop(ctx context.Context, d *Drop) error {
	if err := r.db.WithContext(ctx).Save(d).Error; err != nil {
		if isUniqueViolation(err, "code") {
			return ErrDuplicateDropCode
		}
		if isUniqueViolation(err, "slug") {
			return ErrDuplicateDropSlug
		}
		if isUniqueViolation(err, "") {
			return ErrDuplicateDropCode
		}
		return err
	}
	return nil
}

func (r *SQLRepository) NextDropCode(ctx context.Context) (string, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&Drop{}).Count(&count).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("DROP-%03d", count+1), nil
}

// --- Drop Products ---

func (r *SQLRepository) CreateDropProduct(ctx context.Context, dp *DropProduct) error {
	if err := r.db.WithContext(ctx).Create(dp).Error; err != nil {
		if isUniqueViolation(err, "") {
			return ErrDuplicateDropProduct
		}
		return err
	}
	return nil
}

func (r *SQLRepository) FindDropProductByID(ctx context.Context, id string) (*DropProduct, error) {
	var dp DropProduct
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&dp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDropProductNotFound
		}
		return nil, err
	}
	return &dp, nil
}

func (r *SQLRepository) ListDropProductsByDrop(ctx context.Context, dropID string) ([]DropProduct, error) {
	var dps []DropProduct
	if err := r.db.WithContext(ctx).Where("drop_id = ?", dropID).Order("sort_order asc, created_at asc").Find(&dps).Error; err != nil {
		return nil, err
	}
	return dps, nil
}

func (r *SQLRepository) CountDropProductsByDrop(ctx context.Context, dropID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&DropProduct{}).Where("drop_id = ?", dropID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *SQLRepository) UpdateDropProduct(ctx context.Context, dp *DropProduct) error {
	if err := r.db.WithContext(ctx).Save(dp).Error; err != nil {
		return err
	}
	return nil
}

func (r *SQLRepository) DeleteDropProduct(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&DropProduct{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrDropProductNotFound
	}
	return nil
}

// --- Drop Variants ---

func (r *SQLRepository) CreateDropVariant(ctx context.Context, dv *DropVariant) error {
	if err := r.db.WithContext(ctx).Create(dv).Error; err != nil {
		if isUniqueViolation(err, "") {
			return ErrDuplicateDropVariant
		}
		return err
	}
	return nil
}

func (r *SQLRepository) FindDropVariantByID(ctx context.Context, id string) (*DropVariant, error) {
	var dv DropVariant
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&dv).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDropVariantNotFound
		}
		return nil, err
	}
	return &dv, nil
}

func (r *SQLRepository) FindDropVariantByDropAndVariant(ctx context.Context, dropID, variantID string) (*DropVariant, error) {
	var dv DropVariant
	err := r.db.WithContext(ctx).
		Joins("JOIN drop_products ON drop_products.id = drop_variants.drop_product_id").
		Where("drop_products.drop_id = ? AND drop_variants.variant_id = ?", dropID, variantID).
		First(&dv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDropVariantNotFound
	}
	if err != nil {
		return nil, err
	}
	return &dv, nil
}

func (r *SQLRepository) ListDropVariantsByDropProduct(ctx context.Context, dropProductID string) ([]DropVariant, error) {
	var variants []DropVariant
	if err := r.db.WithContext(ctx).Where("drop_product_id = ?", dropProductID).Order("created_at asc").Find(&variants).Error; err != nil {
		return nil, err
	}
	return variants, nil
}

func (r *SQLRepository) CountDropVariantsByDropProduct(ctx context.Context, dropProductID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&DropVariant{}).Where("drop_product_id = ?", dropProductID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *SQLRepository) UpdateDropVariant(ctx context.Context, dv *DropVariant) error {
	return r.db.WithContext(ctx).Save(dv).Error
}

func (r *SQLRepository) DeleteDropVariant(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&DropVariant{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrDropVariantNotFound
	}
	return nil
}

func (r *SQLRepository) HasOverlappingProductWindow(ctx context.Context, productID, excludingDropID string, startsAt, closesAt time.Time) (bool, error) {
	const query = `SELECT EXISTS (
		SELECT 1
		FROM drop_products dp
		JOIN drops d ON d.id = dp.drop_id
		WHERE dp.product_id = ?
		  AND d.id <> ?
		  AND d.status IN ('scheduled', 'live')
		  AND d.starts_at < ?
		  AND d.closes_at > ?
	)`
	var overlaps bool
	if err := r.db.WithContext(ctx).Raw(query, productID, excludingDropID, closesAt, startsAt).Scan(&overlaps).Error; err != nil {
		return false, err
	}
	return overlaps, nil
}

// --- Helpers ---

func isUniqueViolation(err error, constraintHint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	if constraintHint == "" {
		return true
	}
	return strings.Contains(pgErr.ConstraintName, constraintHint)
}
