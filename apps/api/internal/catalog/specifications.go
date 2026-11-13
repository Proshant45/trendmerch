package catalog

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductSpecification struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID string    `gorm:"type:uuid;not null" json:"product_id"`
	Label     string    `gorm:"type:text;not null" json:"label"`
	Value     string    `gorm:"type:text;not null" json:"value"`
	SortOrder int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ProductSpecification) TableName() string { return "product_specifications" }

func (s *ProductSpecification) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

type ProductSpecificationInput struct {
	Label     string `json:"label"`
	Value     string `json:"value"`
	SortOrder int    `json:"sort_order"`
}

type UpdateProductSpecificationRequest struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type ReorderProductSpecificationsRequest struct {
	SpecificationIDs []string `json:"specification_ids"`
}

type ProductSpecificationResponse struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	SortOrder int    `json:"sort_order"`
}

func normalizeProductSpecification(label, value string, sortOrder int) (string, string, error) {
	label, value = strings.TrimSpace(label), strings.TrimSpace(value)
	if utf8.RuneCountInString(label) < 1 || utf8.RuneCountInString(label) > 80 || utf8.RuneCountInString(value) < 1 || utf8.RuneCountInString(value) > 500 || sortOrder < 0 {
		return "", "", ErrInvalidProductSpecification
	}
	return label, value, nil
}

func ToProductSpecificationResponse(value *ProductSpecification) ProductSpecificationResponse {
	return ProductSpecificationResponse{ID: value.ID, Label: value.Label, Value: value.Value, SortOrder: value.SortOrder}
}

func ToProductSpecificationResponses(values []ProductSpecification) []ProductSpecificationResponse {
	responses := make([]ProductSpecificationResponse, len(values))
	for i := range values {
		responses[i] = ToProductSpecificationResponse(&values[i])
	}
	return responses
}

func (s *service) CreateProductSpecification(ctx context.Context, productID string, req ProductSpecificationInput) (*ProductSpecificationResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	label, value, err := normalizeProductSpecification(req.Label, req.Value, req.SortOrder)
	if err != nil {
		return nil, err
	}
	specification := &ProductSpecification{ProductID: productID, Label: label, Value: value, SortOrder: req.SortOrder}
	if err := s.repo.CreateProductSpecification(ctx, specification); err != nil {
		return nil, err
	}
	response := ToProductSpecificationResponse(specification)
	return &response, nil
}

func (s *service) ListProductSpecifications(ctx context.Context, productID string) ([]ProductSpecificationResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	values, err := s.repo.ListProductSpecifications(ctx, productID)
	if err != nil {
		return nil, err
	}
	return ToProductSpecificationResponses(values), nil
}

func (s *service) UpdateProductSpecification(ctx context.Context, id string, req UpdateProductSpecificationRequest) (*ProductSpecificationResponse, error) {
	specification, err := s.repo.FindProductSpecificationByID(ctx, id)
	if err != nil {
		return nil, err
	}
	label, value, err := normalizeProductSpecification(req.Label, req.Value, specification.SortOrder)
	if err != nil {
		return nil, err
	}
	specification.Label, specification.Value = label, value
	if err := s.repo.UpdateProductSpecification(ctx, specification); err != nil {
		return nil, err
	}
	response := ToProductSpecificationResponse(specification)
	return &response, nil
}

func (s *service) ReorderProductSpecifications(ctx context.Context, productID string, req ReorderProductSpecificationsRequest) ([]ProductSpecificationResponse, error) {
	if _, err := s.repo.FindProductByID(ctx, productID); err != nil {
		return nil, err
	}
	if err := s.repo.ReorderProductSpecifications(ctx, productID, req.SpecificationIDs); err != nil {
		return nil, err
	}
	return s.ListProductSpecifications(ctx, productID)
}

func (s *service) DeleteProductSpecification(ctx context.Context, id string) error {
	return s.repo.DeleteProductSpecification(ctx, id)
}
