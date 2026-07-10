package reviews

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	ReviewStatusPending  = "pending"
	ReviewStatusApproved = "approved"
	ReviewStatusRejected = "rejected"
)

type ProductReview struct {
	ID           string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID    string    `gorm:"type:uuid;not null" json:"product_id"`
	CustomerID   string    `gorm:"type:uuid;not null" json:"customer_id"`
	CustomerName string    `gorm:"type:text;not null" json:"customer_name"`
	Location     string    `gorm:"type:text" json:"location,omitempty"`
	Rating       int       `gorm:"not null" json:"rating"`
	Comment      string    `gorm:"type:text;not null" json:"comment"`
	Status       string    `gorm:"type:text;not null;default:pending" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (ProductReview) TableName() string { return "product_reviews" }

func (pr *ProductReview) BeforeCreate(tx *gorm.DB) error {
	if pr.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		pr.ID = id.String()
	}
	if pr.Status == "" {
		pr.Status = ReviewStatusPending
	}
	return nil
}

type ServiceReview struct {
	ID           string    `gorm:"type:uuid;primaryKey" json:"id"`
	CustomerID   string    `gorm:"type:uuid;not null;unique" json:"customer_id"`
	CustomerName string    `gorm:"type:text;not null" json:"customer_name"`
	Location     string    `gorm:"type:text" json:"location,omitempty"`
	Rating       int       `gorm:"not null" json:"rating"`
	Comment      string    `gorm:"type:text;not null" json:"comment"`
	Status       string    `gorm:"type:text;not null;default:pending" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (ServiceReview) TableName() string { return "service_reviews" }

func (sr *ServiceReview) BeforeCreate(tx *gorm.DB) error {
	if sr.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		sr.ID = id.String()
	}
	if sr.Status == "" {
		sr.Status = ReviewStatusPending
	}
	return nil
}

// --- Request / Response DTOs ---

type CreateProductReviewRequest struct {
	Rating       int    `json:"rating" binding:"required,min=1,max=5"`
	Comment      string `json:"comment" binding:"required"`
	CustomerName string `json:"customer_name"`
	Location     string `json:"location"`
}

type CreateServiceReviewRequest struct {
	Rating       int    `json:"rating" binding:"required,min=1,max=5"`
	Comment      string `json:"comment" binding:"required"`
	CustomerName string `json:"customer_name"`
	Location     string `json:"location"`
}

type UpdateReviewStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type PublicProductReviewResponse struct {
	ID           string    `json:"id"`
	CustomerName string    `json:"customer_name"`
	Location     string    `json:"location,omitempty"`
	Rating       int       `json:"rating"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}

type PublicServiceReviewResponse struct {
	ID           string    `json:"id"`
	CustomerName string    `json:"customer_name"`
	Location     string    `json:"location,omitempty"`
	Rating       int       `json:"rating"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
}

type AdminReviewResponse struct {
	ID           string    `json:"id"`
	ProductID    string    `json:"product_id,omitempty"` // empty for service reviews
	CustomerID   string    `json:"customer_id"`
	CustomerName string    `json:"customer_name"`
	Location     string    `json:"location,omitempty"`
	Rating       int       `json:"rating"`
	Comment      string    `json:"comment"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// --- Cross-Module Interfaces ---

type OrderVerifier interface {
	VerifyProductPurchase(ctx context.Context, customerID string, productID string) (bool, error)
	VerifyAnyCompletedPurchase(ctx context.Context, customerID string) (bool, error)
}

type CustomerProfile struct {
	Name            string
	DefaultDistrict string
}

type CustomerProfileReader interface {
	GetProfile(ctx context.Context, customerID string) (*CustomerProfile, error)
}
