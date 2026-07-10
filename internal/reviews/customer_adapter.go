package reviews

import (
	"context"
	"trendmerch-api/internal/customer"
)

type CustomerServiceProfileReader struct {
	customerSvc customer.Service
}

func NewCustomerServiceProfileReader(customerSvc customer.Service) CustomerProfileReader {
	return &CustomerServiceProfileReader{customerSvc: customerSvc}
}

func (r *CustomerServiceProfileReader) GetProfile(ctx context.Context, customerID string) (*CustomerProfile, error) {
	c, err := r.customerSvc.FindByID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	return &CustomerProfile{
		Name:            c.Name,
		DefaultDistrict: c.DefaultDistrict,
	}, nil
}
