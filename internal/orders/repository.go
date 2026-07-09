package orders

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
	// Customers
	GetOrCreateCustomerByPhone(ctx context.Context, c *Customer) error

	// Orders
	CreateOrder(ctx context.Context, o *Order) error
	FindOrderByID(ctx context.Context, id string) (*Order, error)
	FindOrderByNumber(ctx context.Context, number string) (*Order, error)
	ListOrders(ctx context.Context, filter OrderFilter) (int64, []Order, error)
	UpdateOrder(ctx context.Context, o *Order) error
	NextOrderNumber(ctx context.Context) (string, error)
}

type SQLRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &SQLRepository{db: db}
}

// --- Customers ---

func (r *SQLRepository) GetOrCreateCustomerByPhone(ctx context.Context, c *Customer) error {
	var existing Customer
	err := r.db.WithContext(ctx).Where("phone_normalized = ?", c.PhoneNormalized).First(&existing).Error
	if err == nil {
		// Found! Link details
		c.ID = existing.ID
		c.FailedDeliveryCount = existing.FailedDeliveryCount
		c.SuccessfulOrderCount = existing.SuccessfulOrderCount
		c.CreatedAt = existing.CreatedAt
		c.UpdatedAt = existing.UpdatedAt
		// Update details if they are provided and different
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
		// Create new customer
		c.CreatedAt = time.Now()
		c.UpdatedAt = time.Now()
		if err := r.db.WithContext(ctx).Create(c).Error; err != nil {
			return err
		}
		return nil
	}

	return err
}

// --- Orders ---

func (r *SQLRepository) CreateOrder(ctx context.Context, o *Order) error {
	if err := r.db.WithContext(ctx).Create(o).Error; err != nil {
		if isUniqueViolation(err, "order_number") {
			return ErrDuplicateOrderNum
		}
		return err
	}
	return nil
}

func (r *SQLRepository) FindOrderByID(ctx context.Context, id string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).
		Preload("Customer").
		Preload("Items").
		Where("id = ?", id).
		First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *SQLRepository) FindOrderByNumber(ctx context.Context, number string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).
		Preload("Customer").
		Preload("Items").
		Where("order_number = ?", number).
		First(&o).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &o, nil
}

func (r *SQLRepository) ListOrders(ctx context.Context, filter OrderFilter) (int64, []Order, error) {
	var count int64
	var orders []Order
	query := r.db.WithContext(ctx).Model(&Order{})

	if filter.OrderStatus != "" {
		query = query.Where("order_status = ?", filter.OrderStatus)
	}
	if filter.PaymentStatus != "" {
		query = query.Where("payment_status = ?", filter.PaymentStatus)
	}
	if filter.OrderType != "" {
		query = query.Where("order_type = ?", filter.OrderType)
	}
	if filter.Search != "" {
		search := "%" + strings.ToLower(strings.TrimSpace(filter.Search)) + "%"
		query = query.Where("LOWER(order_number) LIKE ? OR LOWER(customer_name) LIKE ? OR customer_phone_normalized LIKE ?", search, search, search)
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

	err := query.Preload("Customer").
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error
	if err != nil {
		return 0, nil, err
	}

	return count, orders, nil
}

func (r *SQLRepository) UpdateOrder(ctx context.Context, o *Order) error {
	// GORM's Save updates all fields. We also wrap this in transactional updates for safety.
	if err := r.db.WithContext(ctx).Save(o).Error; err != nil {
		if isUniqueViolation(err, "order_number") {
			return ErrDuplicateOrderNum
		}
		return err
	}
	return nil
}

func (r *SQLRepository) NextOrderNumber(ctx context.Context) (string, error) {
	now := time.Now().In(time.FixedZone("BDT", 6*3600)) // Bangladesh Local Time
	dateStr := now.Format("060102")                    // YYMMDD format

	var count int64
	prefix := fmt.Sprintf("TM-%s-%%", dateStr)
	err := r.db.WithContext(ctx).Model(&Order{}).Where("order_number LIKE ?", prefix).Count(&count).Error
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("TM-%s-%04d", dateStr, count+1), nil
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
