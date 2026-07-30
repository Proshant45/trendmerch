package admin

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type Repository interface {
	DB() *gorm.DB
	WithTx(tx *gorm.DB) Repository
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	ListPermissions(ctx context.Context, userID string) ([]string, error)
	List(ctx context.Context, filter UserFilter) ([]User, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	MarkLogin(ctx context.Context, id string, at time.Time) error
}

func (r *SQLRepository) ListPermissions(ctx context.Context, userID string) ([]string, error) {
	var permissions []string
	if err := r.db.WithContext(ctx).Table("admin_permissions").Where("user_id = ?", userID).Order("permission").Pluck("permission", &permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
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

func (r *SQLRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).
		Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).
		First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *SQLRepository) FindByID(ctx context.Context, id string) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *SQLRepository) List(ctx context.Context, filter UserFilter) ([]User, error) {
	query := r.db.WithContext(ctx).Model(&User{})
	if filter.Role != "" {
		query = query.Where("role = ?", filter.Role)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	var users []User
	if err := query.Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *SQLRepository) Create(ctx context.Context, user *User) error {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		permissions := []string{PermissionCatalogManage, PermissionOrdersManage, PermissionDropsManage, PermissionSupportManage}
		if user.Role == UserRoleAdmin {
			permissions = []string{PermissionCatalogManage, PermissionInventoryAdjust, PermissionOrdersManage, PermissionPaymentsManage, PermissionPromotionsManage, PermissionDropsManage, PermissionDropsActivate, PermissionDropsCancel, PermissionDropsFinalize, PermissionDropsProductionManage, PermissionDropsMinimumOverride, PermissionDropsPromiseChange, PermissionDropsReadyStockRestore, PermissionRefundsManage, PermissionSubscribersManage, PermissionSupportManage, PermissionDashboardFinanceView}
		}
		for _, permission := range permissions {
			if err := tx.Exec("INSERT INTO admin_permissions(user_id,permission) VALUES (?,?) ON CONFLICT DO NOTHING", user.ID, permission).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateUser
		}
		return err
	}
	return nil
}

func (r *SQLRepository) Update(ctx context.Context, user *User) error {
	result := r.db.WithContext(ctx).
		Model(&User{}).
		Where("id = ?", user.ID).
		Updates(map[string]interface{}{
			"name":          strings.TrimSpace(user.Name),
			"email":         strings.ToLower(strings.TrimSpace(user.Email)),
			"password_hash": user.PasswordHash,
			"role":          user.Role,
			"status":        user.Status,
			"auth_version":  user.AuthVersion,
			"updated_at":    gorm.Expr("now()"),
		})
	if result.Error != nil {
		if isUniqueViolation(result.Error) {
			return ErrDuplicateUser
		}
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *SQLRepository) MarkLogin(ctx context.Context, id string, at time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&User{}).
		Where("id = ?", id).
		Update("last_login_at", at)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
