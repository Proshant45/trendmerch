package catalog

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

func (r *SQLRepository) CreateProductSpecification(ctx context.Context, specification *ProductSpecification) error {
	err := r.db.WithContext(ctx).Create(specification).Error
	if isUniqueViolation(err) {
		return ErrDuplicateProductSpecification
	}
	return err
}

func (r *SQLRepository) FindProductSpecificationByID(ctx context.Context, id string) (*ProductSpecification, error) {
	var specification ProductSpecification
	if err := r.db.WithContext(ctx).First(&specification, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductSpecificationNotFound
		}
		return nil, err
	}
	return &specification, nil
}

func (r *SQLRepository) ListProductSpecifications(ctx context.Context, productID string) ([]ProductSpecification, error) {
	var specifications []ProductSpecification
	err := r.db.WithContext(ctx).Where("product_id = ?", productID).Order("sort_order asc, created_at asc").Find(&specifications).Error
	return specifications, err
}

func (r *SQLRepository) UpdateProductSpecification(ctx context.Context, specification *ProductSpecification) error {
	err := r.db.WithContext(ctx).Save(specification).Error
	if isUniqueViolation(err) {
		return ErrDuplicateProductSpecification
	}
	return err
}

func (r *SQLRepository) ReorderProductSpecifications(ctx context.Context, productID string, specificationIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count, total int64
		if len(specificationIDs) > 0 {
			if err := tx.Model(&ProductSpecification{}).Where("product_id = ? AND id IN ?", productID, specificationIDs).Count(&count).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&ProductSpecification{}).Where("product_id = ?", productID).Count(&total).Error; err != nil {
			return err
		}
		if count != int64(len(specificationIDs)) || total != int64(len(specificationIDs)) {
			return ErrInvalidProductSpecification
		}
		for index, id := range specificationIDs {
			if err := tx.Model(&ProductSpecification{}).Where("id = ? AND product_id = ?", id, productID).Update("sort_order", index).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *SQLRepository) DeleteProductSpecification(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&ProductSpecification{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrProductSpecificationNotFound
	}
	return nil
}
