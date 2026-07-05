package auth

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
	GetAdminByEmail(ctx context.Context, email string) (*AdminUser, error)
	GetAdminByID(ctx context.Context, id string) (*AdminUser, error)
	CreateAdmin(ctx context.Context, admin *AdminUser) error
	MarkLogin(ctx context.Context, id string, at time.Time) error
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

func (r *SQLRepository) GetAdminByEmail(ctx context.Context, email string) (*AdminUser, error) {
	var admin AdminUser
	if err := r.db.WithContext(ctx).
		Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).
		First(&admin).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAdminNotFound
		}
		return nil, err
	}
	return &admin, nil
}

func (r *SQLRepository) GetAdminByID(ctx context.Context, id string) (*AdminUser, error) {
	var admin AdminUser
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&admin).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAdminNotFound
		}
		return nil, err
	}
	return &admin, nil
}

func (r *SQLRepository) CreateAdmin(ctx context.Context, admin *AdminUser) error {
	if err := r.db.WithContext(ctx).Create(admin).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateAdmin
		}
		return err
	}
	return nil
}

func (r *SQLRepository) MarkLogin(ctx context.Context, id string, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&AdminUser{}).
		Where("id = ?", id).
		Update("last_login_at", at).
		Error
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
