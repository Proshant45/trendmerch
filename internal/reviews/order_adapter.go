package reviews

import (
	"context"
	"gorm.io/gorm"
)

type DbOrderVerifier struct {
	db *gorm.DB
}

func NewDbOrderVerifier(db *gorm.DB) OrderVerifier {
	return &DbOrderVerifier{db: db}
}

func (v *DbOrderVerifier) VerifyProductPurchase(ctx context.Context, customerID string, productID string) (bool, error) {
	var count int64
	err := v.db.WithContext(ctx).Table("orders").
		Joins("JOIN order_items ON order_items.order_id = orders.id").
		Where("orders.customer_id = ? AND (orders.order_status = 'delivered' OR orders.order_status = 'completed') AND order_items.product_id = ?", customerID, productID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (v *DbOrderVerifier) VerifyAnyCompletedPurchase(ctx context.Context, customerID string) (bool, error) {
	var count int64
	err := v.db.WithContext(ctx).Table("orders").
		Where("customer_id = ? AND (order_status = 'delivered' OR order_status = 'completed')", customerID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
