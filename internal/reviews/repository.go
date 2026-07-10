package reviews

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type Repository interface {
	DB() *gorm.DB
	WithTx(tx *gorm.DB) Repository

	// Product Reviews
	CreateProductReview(ctx context.Context, r *ProductReview) error
	FindProductReviewByID(ctx context.Context, id string) (*ProductReview, error)
	FindProductReviewByProductAndCustomer(ctx context.Context, productID, customerID string) (*ProductReview, error)
	ListProductReviews(ctx context.Context, productID string, status string, page, limit int) (int64, []ProductReview, error)
	UpdateProductReviewStatus(ctx context.Context, id string, status string) error

	// Service Reviews
	CreateServiceReview(ctx context.Context, r *ServiceReview) error
	FindServiceReviewByID(ctx context.Context, id string) (*ServiceReview, error)
	ListServiceReviews(ctx context.Context, status string, page, limit int) (int64, []ServiceReview, error)
	UpdateServiceReviewStatus(ctx context.Context, id string, status string) error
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

// --- Product Reviews ---

func (r *SQLRepository) CreateProductReview(ctx context.Context, pr *ProductReview) error {
	if err := r.db.WithContext(ctx).Create(pr).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateReview
		}
		return err
	}
	return nil
}

func (r *SQLRepository) FindProductReviewByID(ctx context.Context, id string) (*ProductReview, error) {
	var pr ProductReview
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&pr).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReviewNotFound
		}
		return nil, err
	}
	return &pr, nil
}

func (r *SQLRepository) FindProductReviewByProductAndCustomer(ctx context.Context, productID, customerID string) (*ProductReview, error) {
	var pr ProductReview
	if err := r.db.WithContext(ctx).Where("product_id = ? AND customer_id = ?", productID, customerID).First(&pr).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReviewNotFound
		}
		return nil, err
	}
	return &pr, nil
}

func (r *SQLRepository) ListProductReviews(ctx context.Context, productID string, status string, page, limit int) (int64, []ProductReview, error) {
	var total int64
	var reviews []ProductReview

	query := r.db.WithContext(ctx).Model(&ProductReview{})
	if productID != "" {
		query = query.Where("product_id = ?", productID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	offset := (page - 1) * limit
	if err := query.Order("created_at desc").Offset(offset).Limit(limit).Find(&reviews).Error; err != nil {
		return 0, nil, err
	}

	return total, reviews, nil
}

func (r *SQLRepository) UpdateProductReviewStatus(ctx context.Context, id string, status string) error {
	result := r.db.WithContext(ctx).Model(&ProductReview{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrReviewNotFound
	}
	return nil
}

// --- Service Reviews ---

func (r *SQLRepository) CreateServiceReview(ctx context.Context, sr *ServiceReview) error {
	if err := r.db.WithContext(ctx).Create(sr).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateServiceRev
		}
		return err
	}
	return nil
}

func (r *SQLRepository) FindServiceReviewByID(ctx context.Context, id string) (*ServiceReview, error) {
	var sr ServiceReview
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&sr).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReviewNotFound
		}
		return nil, err
	}
	return &sr, nil
}

func (r *SQLRepository) ListServiceReviews(ctx context.Context, status string, page, limit int) (int64, []ServiceReview, error) {
	var total int64
	var reviews []ServiceReview

	query := r.db.WithContext(ctx).Model(&ServiceReview{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}

	offset := (page - 1) * limit
	if err := query.Order("created_at desc").Offset(offset).Limit(limit).Find(&reviews).Error; err != nil {
		return 0, nil, err
	}

	return total, reviews, nil
}

func (r *SQLRepository) UpdateServiceReviewStatus(ctx context.Context, id string, status string) error {
	result := r.db.WithContext(ctx).Model(&ServiceReview{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrReviewNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
