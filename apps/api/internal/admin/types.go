package admin

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	UserRoleAdmin   = "admin"
	UserRoleManager = "manager"

	UserStatusActive                 = "active"
	UserStatusInactive               = "inactive"
	PermissionCatalogManage          = "catalog.manage"
	PermissionInventoryAdjust        = "inventory.adjust"
	PermissionOrdersManage           = "orders.manage"
	PermissionPaymentsManage         = "payments.manage"
	PermissionPromotionsManage       = "promotions.manage"
	PermissionDropsManage            = "drops.manage"
	PermissionDropsActivate          = "drops.activate"
	PermissionDropsCancel            = "drops.cancel"
	PermissionDropsFinalize          = "drops.finalize"
	PermissionDropsProductionManage  = "drops.production.manage"
	PermissionDropsMinimumOverride   = "drops.minimum.override"
	PermissionDropsPromiseChange     = "drops.promise.change"
	PermissionDropsReadyStockRestore = "drops.ready_stock.restore"
	PermissionRefundsManage          = "refunds.manage"
	PermissionSubscribersManage      = "subscribers.manage"
	PermissionSupportManage          = "support.manage"
	PermissionDashboardFinanceView   = "dashboard.finance.view"
)

type User struct {
	ID           string     `gorm:"type:uuid;primaryKey" json:"id"`
	Name         string     `gorm:"type:text;not null" json:"name"`
	Email        string     `gorm:"type:text;uniqueIndex;not null" json:"email"`
	PasswordHash string     `gorm:"type:text;not null" json:"-"`
	Role         string     `gorm:"type:text;not null" json:"role"`
	Status       string     `gorm:"type:text;not null;default:active" json:"status"`
	AuthVersion  int64      `gorm:"not null;default:1" json:"-"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		u.ID = id.String()
	}
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	if u.AuthVersion == 0 {
		u.AuthVersion = 1
	}
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	return nil
}

type UserResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	Permissions []string   `json:"permissions,omitempty"`
}

type Actor struct {
	UserID string
	Role   string
}

type UserFilter struct {
	Role   string
	Status string
}

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
	Status   string `json:"status,omitempty"`
}

type UpdateUserRequest struct {
	Name   *string `json:"name,omitempty"`
	Email  *string `json:"email,omitempty"`
	Role   *string `json:"role,omitempty"`
	Status *string `json:"status,omitempty"`
}

type UpdateUserPasswordRequest struct {
	Password string `json:"password" binding:"required"`
}

func ToUserResponse(user *User) UserResponse {
	return UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
	}
}
