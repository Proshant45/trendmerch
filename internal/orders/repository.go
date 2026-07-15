package orders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	// Orders
	CreateOrder(ctx context.Context, o *Order) error
	FindOrderByID(ctx context.Context, id string) (*Order, error)
	FindOrderByIDForUpdate(ctx context.Context, id string) (*Order, error)
	FindOrderByNumber(ctx context.Context, number string) (*Order, error)
	ListOrders(ctx context.Context, filter OrderFilter) (int64, []Order, error)
	UpdateOrder(ctx context.Context, o *Order) error
	NextOrderNumber(ctx context.Context) (string, error)
	FindCheckoutIdempotency(ctx context.Context, key string) (*checkoutIdempotencyRecord, error)
	CreateCheckoutIdempotency(ctx context.Context, record *checkoutIdempotencyRecord) error
}

type ShippingWeightSnapshotRepository interface {
	BackfillMissingShippingWeightSnapshots(ctx context.Context, orderID string) (bool, error)
}

func (r *SQLRepository) FindCheckoutIdempotency(ctx context.Context, key string) (*checkoutIdempotencyRecord, error) {
	var record checkoutIdempotencyRecord
	err := r.db.WithContext(ctx).Where("key = ?", key).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *SQLRepository) CreateCheckoutIdempotency(ctx context.Context, record *checkoutIdempotencyRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

type SQLRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &SQLRepository{db: db}
}

func NewShippingWeightSnapshotRepository(db *gorm.DB) ShippingWeightSnapshotRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) BackfillMissingShippingWeightSnapshots(ctx context.Context, orderID string) (bool, error) {
	result := r.db.WithContext(ctx).Exec(`
		UPDATE order_items AS item
		SET unit_shipping_weight_grams = variant.shipping_weight_grams
		FROM product_variants AS variant
		WHERE item.order_id = ?
		  AND item.variant_id = variant.id
		  AND item.unit_shipping_weight_grams IS NULL
		  AND variant.shipping_weight_grams IS NOT NULL`, orderID)
	return result.RowsAffected > 0, result.Error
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

func (r *SQLRepository) FindOrderByIDForUpdate(ctx context.Context, id string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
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
	if filter.CustomerID != "" {
		query = query.Where("customer_id = ?", filter.CustomerID)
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

	listQuery := query.
		Order("created_at desc").
		Limit(limit).
		Offset(offset)
	if filter.CustomerID != "" {
		listQuery = listQuery.Preload("Items")
	}
	err := listQuery.Find(&orders).Error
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
	dateStr := now.Format("060102")                     // YYMMDD format
	dateKey := now.Format("2006-01-02")
	prefix := fmt.Sprintf("TM-%s-%%", dateStr)

	var value int64
	err := r.db.WithContext(ctx).Raw(`
		WITH existing AS (
			SELECT COALESCE(MAX(CAST(substring(order_number FROM '^TM-[0-9]{6}-([0-9]+)$') AS bigint)), 0) AS last_value
			FROM orders
			WHERE order_number LIKE ?
		)
		INSERT INTO order_number_counters (order_date, last_value)
		SELECT ?::date, existing.last_value + 1 FROM existing
		ON CONFLICT (order_date) DO UPDATE
		SET last_value = order_number_counters.last_value + 1
		RETURNING last_value
	`, prefix, dateKey).Scan(&value).Error
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("TM-%s-%04d", dateStr, value), nil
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
