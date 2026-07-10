package customer

import (
	"context"
	"strings"
	"time"

	"trendmerch-api/internal/auth"
)

// OrderReader provides cross-module access to orders for the customer's own order listing.
type OrderReader interface {
	ListOrdersByCustomer(ctx context.Context, customerID string, page, limit int) (*OrderListResult, error)
}

// OrderListResult is the cross-module DTO for paginated order results.
type OrderListResult struct {
	Total int64
	Page  int
	Limit int
	Data  []OrderSummary
}

// OrderSummary is a slim order representation for customer-facing listing.
type OrderSummary struct {
	ID             string    `json:"id"`
	OrderNumber    string    `json:"order_number"`
	OrderType      string    `json:"order_type"`
	Total          int       `json:"total"`
	AmountDue      int       `json:"amount_due"`
	OrderStatus    string    `json:"order_status"`
	PaymentStatus  string    `json:"payment_status"`
	DeliveryStatus string    `json:"delivery_status"`
	CreatedAt      time.Time `json:"created_at"`
}

type Service interface {
	// Customer auth
	RequestOTP(ctx context.Context, req RequestOTPRequest) error
	VerifyOTP(ctx context.Context, req VerifyOTPRequest) (*CustomerAuthResponse, error)

	// Customer self-service
	GetProfile(ctx context.Context, customerID string) (*CustomerProfileResponse, error)
	UpdateProfile(ctx context.Context, customerID string, req UpdateProfileRequest) (*CustomerProfileResponse, error)

	// Admin customer management
	GetCustomer(ctx context.Context, id string) (*CustomerResponse, error)
	ListCustomers(ctx context.Context, filter CustomerFilter) (*CustomerListResponse, error)
	UpdateCustomer(ctx context.Context, id string, req AdminUpdateCustomerRequest) (*CustomerResponse, error)
	DeleteCustomer(ctx context.Context, id string) error

	// Cross-module helpers
	FindByID(ctx context.Context, id string) (*Customer, error)
	GetOrCreateByPhone(ctx context.Context, phoneRaw, name string) (*Customer, error)
}

type service struct {
	repo      Repository
	otpSender OTPSender
	jwt       *auth.JWTManager
}

func NewService(repo Repository, otpSender OTPSender, jwt *auth.JWTManager) Service {
	return &service{
		repo:      repo,
		otpSender: otpSender,
		jwt:       jwt,
	}
}

// --- Customer Auth ---

func (s *service) RequestOTP(ctx context.Context, req RequestOTPRequest) error {
	normalized, err := NormalizePhone(req.Phone)
	if err != nil {
		return err
	}

	// Rate limit check
	since := time.Now().Add(-OTPRateLimitWindow)
	count, err := s.repo.CountRecentOTPs(ctx, normalized, since)
	if err != nil {
		return err
	}
	if count >= int64(OTPRateLimitMax) {
		return ErrOTPRateLimited
	}

	// Generate OTP
	code, err := GenerateOTP()
	if err != nil {
		return err
	}

	otp := &CustomerOTP{
		PhoneNormalized: normalized,
		OTPCode:         code,
		ExpiresAt:       time.Now().Add(time.Duration(OTPExpiryMinutes) * time.Minute),
		Attempts:        0,
		Verified:        false,
		CreatedAt:       time.Now(),
	}

	if err := s.repo.CreateOTP(ctx, otp); err != nil {
		return err
	}

	// Send OTP via configured sender (console in dev, SMS in prod)
	return s.otpSender.Send(normalized, code)
}

func (s *service) VerifyOTP(ctx context.Context, req VerifyOTPRequest) (*CustomerAuthResponse, error) {
	normalized, err := NormalizePhone(req.Phone)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.OTP)
	if code == "" {
		return nil, ErrOTPInvalid
	}

	otp, err := s.repo.FindLatestOTP(ctx, normalized)
	if err != nil {
		return nil, err
	}

	// Check expiry
	if time.Now().After(otp.ExpiresAt) {
		return nil, ErrOTPExpired
	}

	// Check max attempts
	if otp.Attempts >= OTPMaxAttempts {
		return nil, ErrOTPMaxAttempts
	}

	// Increment attempts before checking the code
	if err := s.repo.IncrementOTPAttempts(ctx, otp.ID); err != nil {
		return nil, err
	}

	// Verify the code
	if otp.OTPCode != code {
		return nil, ErrOTPInvalid
	}

	// Mark as verified
	if err := s.repo.MarkOTPVerified(ctx, otp.ID); err != nil {
		return nil, err
	}

	// Find or create customer
	cust := &Customer{
		PhoneRaw:        req.Phone,
		PhoneNormalized: normalized,
	}
	if err := s.repo.GetOrCreateByPhone(ctx, cust); err != nil {
		return nil, err
	}

	// Generate JWT
	principal := auth.Principal{
		UserID: cust.ID,
		Phone:  cust.PhoneNormalized,
		Type:   auth.PrincipalTypeCustomer,
	}
	token, err := s.jwt.Generate(principal)
	if err != nil {
		return nil, err
	}

	return &CustomerAuthResponse{
		Token:    token,
		Customer: ToCustomerProfileResponse(cust),
	}, nil
}

// --- Customer Self-Service ---

func (s *service) GetProfile(ctx context.Context, customerID string) (*CustomerProfileResponse, error) {
	c, err := s.repo.FindByID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	resp := ToCustomerProfileResponse(c)
	return &resp, nil
}

func (s *service) UpdateProfile(ctx context.Context, customerID string, req UpdateProfileRequest) (*CustomerProfileResponse, error) {
	c, err := s.repo.FindByID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		c.Name = strings.TrimSpace(*req.Name)
	}
	if req.Email != nil {
		c.Email = strings.TrimSpace(*req.Email)
	}
	if req.DefaultDistrict != nil {
		c.DefaultDistrict = strings.TrimSpace(*req.DefaultDistrict)
	}
	if req.DefaultArea != nil {
		c.DefaultArea = strings.TrimSpace(*req.DefaultArea)
	}
	if req.DefaultAddress != nil {
		c.DefaultAddress = strings.TrimSpace(*req.DefaultAddress)
	}

	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}

	resp := ToCustomerProfileResponse(c)
	return &resp, nil
}

// --- Admin Customer Management ---

func (s *service) GetCustomer(ctx context.Context, id string) (*CustomerResponse, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := ToCustomerResponse(c)
	return &resp, nil
}

func (s *service) ListCustomers(ctx context.Context, filter CustomerFilter) (*CustomerListResponse, error) {
	total, customers, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	resps := make([]CustomerResponse, len(customers))
	for i := range customers {
		resps[i] = ToCustomerResponse(&customers[i])
	}

	return &CustomerListResponse{
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
		Data:  resps,
	}, nil
}

func (s *service) UpdateCustomer(ctx context.Context, id string, req AdminUpdateCustomerRequest) (*CustomerResponse, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		c.Name = strings.TrimSpace(*req.Name)
	}
	if req.Email != nil {
		c.Email = strings.TrimSpace(*req.Email)
	}
	if req.DefaultDistrict != nil {
		c.DefaultDistrict = strings.TrimSpace(*req.DefaultDistrict)
	}
	if req.DefaultArea != nil {
		c.DefaultArea = strings.TrimSpace(*req.DefaultArea)
	}
	if req.DefaultAddress != nil {
		c.DefaultAddress = strings.TrimSpace(*req.DefaultAddress)
	}
	if req.Notes != nil {
		c.Notes = strings.TrimSpace(*req.Notes)
	}

	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}

	resp := ToCustomerResponse(c)
	return &resp, nil
}

func (s *service) DeleteCustomer(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// --- Cross-Module Helpers ---

func (s *service) FindByID(ctx context.Context, id string) (*Customer, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *service) GetOrCreateByPhone(ctx context.Context, phoneRaw, name string) (*Customer, error) {
	normalized, err := NormalizePhone(phoneRaw)
	if err != nil {
		return nil, err
	}

	cust := &Customer{
		Name:            strings.TrimSpace(name),
		PhoneRaw:        strings.TrimSpace(phoneRaw),
		PhoneNormalized: normalized,
	}
	if err := s.repo.GetOrCreateByPhone(ctx, cust); err != nil {
		return nil, err
	}
	return cust, nil
}
