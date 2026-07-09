package orders

import (
	"context"

	"trendmerch-api/internal/customer"
)

type customerReaderAdapter struct {
	svc customer.Service
}

// NewCustomerReader creates a CustomerReader adapter from the customer service.
func NewCustomerReader(svc customer.Service) CustomerReader {
	return &customerReaderAdapter{svc: svc}
}

func (a *customerReaderAdapter) GetCustomer(ctx context.Context, customerID string) (*CustomerInfo, error) {
	c, err := a.svc.FindByID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	return &CustomerInfo{
		ID:              c.ID,
		Name:            c.Name,
		PhoneRaw:        c.PhoneRaw,
		PhoneNormalized: c.PhoneNormalized,
		Email:           c.Email,
		DefaultDistrict: c.DefaultDistrict,
		DefaultArea:     c.DefaultArea,
		DefaultAddress:  c.DefaultAddress,
	}, nil
}

func (a *customerReaderAdapter) GetOrCreateByPhone(ctx context.Context, phoneRaw string, name string) (*CustomerInfo, error) {
	c, err := a.svc.GetOrCreateByPhone(ctx, phoneRaw, name)
	if err != nil {
		return nil, err
	}
	return &CustomerInfo{
		ID:              c.ID,
		Name:            c.Name,
		PhoneRaw:        c.PhoneRaw,
		PhoneNormalized: c.PhoneNormalized,
		Email:           c.Email,
		DefaultDistrict: c.DefaultDistrict,
		DefaultArea:     c.DefaultArea,
		DefaultAddress:  c.DefaultAddress,
	}, nil
}
