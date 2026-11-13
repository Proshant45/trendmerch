package customer

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Repository interface {
	// Customers
	FindByID(ctx context.Context, id string) (*Customer, error)
	FindByPhone(ctx context.Context, phoneNormalized string) (*Customer, error)
	GetOrCreateByPhone(ctx context.Context, c *Customer) error
	Update(ctx context.Context, c *Customer) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter CustomerFilter) (int64, []Customer, error)

	// OTP
	CreateOTP(ctx context.Context, otp *CustomerOTP) error
	FindLatestOTP(ctx context.Context, phoneNormalized string) (*CustomerOTP, error)
	CountRecentOTPs(ctx context.Context, phoneNormalized string, since time.Time) (int64, error)
	IncrementOTPAttempts(ctx context.Context, otpID string) error
	MarkOTPVerified(ctx context.Context, otpID string) error
}

type SQLRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

// --- Customers ---

func (r *SQLRepository) FindByID(ctx context.Context, id string) (*Customer, error) {
	var c Customer
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCustomerNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *SQLRepository) FindByPhone(ctx context.Context, phoneNormalized string) (*Customer, error) {
	var c Customer
	err := r.db.WithContext(ctx).Where("phone_normalized = ?", phoneNormalized).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCustomerNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *SQLRepository) GetOrCreateByPhone(ctx context.Context, c *Customer) error {
	var existing Customer
	err := r.db.WithContext(ctx).Where("phone_normalized = ?", c.PhoneNormalized).First(&existing).Error
	if err == nil {
		// Found — link existing data
		c.ID = existing.ID
		c.FailedDeliveryCount = existing.FailedDeliveryCount
		c.SuccessfulOrderCount = existing.SuccessfulOrderCount
		c.CreatedAt = existing.CreatedAt
		c.UpdatedAt = existing.UpdatedAt

		// Update details if provided and different
		updates := map[string]any{}
		if c.Name != "" && c.Name != existing.Name {
			updates["name"] = c.Name
		}
		if c.Email != "" && c.Email != existing.Email {
			updates["email"] = c.Email
		}
		if c.DefaultAddress != "" && c.DefaultAddress != existing.DefaultAddress {
			updates["default_address"] = c.DefaultAddress
		}
		if c.DefaultDistrict != "" && c.DefaultDistrict != existing.DefaultDistrict {
			updates["default_district"] = c.DefaultDistrict
		}
		if c.DefaultArea != "" && c.DefaultArea != existing.DefaultArea {
			updates["default_area"] = c.DefaultArea
		}

		if len(updates) > 0 {
			updates["updated_at"] = time.Now()
			if err := r.db.WithContext(ctx).Model(&Customer{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		now := time.Now()
		c.CreatedAt = now
		c.UpdatedAt = now
		if err := r.db.WithContext(ctx).Create(c).Error; err != nil {
			return err
		}
		return nil
	}

	return err
}

func (r *SQLRepository) Update(ctx context.Context, c *Customer) error {
	c.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(c).Error
}

func (r *SQLRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&Customer{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

func (r *SQLRepository) List(ctx context.Context, filter CustomerFilter) (int64, []Customer, error) {
	var count int64
	var customers []Customer
	query := r.db.WithContext(ctx).Model(&Customer{})

	if filter.Search != "" {
		search := "%" + strings.ToLower(strings.TrimSpace(filter.Search)) + "%"
		query = query.Where("LOWER(name) LIKE ? OR phone_normalized LIKE ? OR LOWER(email) LIKE ?", search, search, search)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, nil, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&customers).Error
	if err != nil {
		return 0, nil, err
	}

	return count, customers, nil
}

// --- OTP ---

func (r *SQLRepository) CreateOTP(ctx context.Context, otp *CustomerOTP) error {
	return r.db.WithContext(ctx).Create(otp).Error
}

func (r *SQLRepository) FindLatestOTP(ctx context.Context, phoneNormalized string) (*CustomerOTP, error) {
	var otp CustomerOTP
	err := r.db.WithContext(ctx).
		Where("phone_normalized = ? AND verified = false", phoneNormalized).
		Order("created_at desc").
		First(&otp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOTPInvalid
		}
		return nil, err
	}
	return &otp, nil
}

func (r *SQLRepository) CountRecentOTPs(ctx context.Context, phoneNormalized string, since time.Time) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&CustomerOTP{}).
		Where("phone_normalized = ? AND created_at >= ?", phoneNormalized, since).
		Count(&count).Error
	return count, err
}

func (r *SQLRepository) IncrementOTPAttempts(ctx context.Context, otpID string) error {
	return r.db.WithContext(ctx).
		Model(&CustomerOTP{}).
		Where("id = ?", otpID).
		Update("attempts", gorm.Expr("attempts + 1")).Error
}

func (r *SQLRepository) MarkOTPVerified(ctx context.Context, otpID string) error {
	return r.db.WithContext(ctx).
		Model(&CustomerOTP{}).
		Where("id = ?", otpID).
		Update("verified", true).Error
}
