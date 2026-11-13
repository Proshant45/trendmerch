package customer

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"trendmerch-api/internal/auth"
)

// --- Fake OTPSender ---

type fakeOTPSender struct {
	sent map[string]string
}

func newFakeOTPSender() *fakeOTPSender {
	return &fakeOTPSender{sent: make(map[string]string)}
}

func (s *fakeOTPSender) Send(phone string, otp string) error {
	s.sent[phone] = otp
	return nil
}

// --- Fake Repository ---

type fakeRepository struct {
	customers map[string]*Customer
	otps      map[string]*CustomerOTP
	otpCount  int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		customers: make(map[string]*Customer),
		otps:      make(map[string]*CustomerOTP),
	}
}

func (r *fakeRepository) FindByID(ctx context.Context, id string) (*Customer, error) {
	c, ok := r.customers[id]
	if !ok {
		return nil, ErrCustomerNotFound
	}
	return c, nil
}

func (r *fakeRepository) FindByPhone(ctx context.Context, phoneNormalized string) (*Customer, error) {
	for _, c := range r.customers {
		if c.PhoneNormalized == phoneNormalized {
			return c, nil
		}
	}
	return nil, ErrCustomerNotFound
}

func (r *fakeRepository) GetOrCreateByPhone(ctx context.Context, c *Customer) error {
	for _, existing := range r.customers {
		if existing.PhoneNormalized == c.PhoneNormalized {
			c.ID = existing.ID
			c.Name = existing.Name
			c.Email = existing.Email
			c.DefaultAddress = existing.DefaultAddress
			c.DefaultDistrict = existing.DefaultDistrict
			c.DefaultArea = existing.DefaultArea
			c.FailedDeliveryCount = existing.FailedDeliveryCount
			c.SuccessfulOrderCount = existing.SuccessfulOrderCount
			c.CreatedAt = existing.CreatedAt
			c.UpdatedAt = existing.UpdatedAt
			return nil
		}
	}
	if c.ID == "" {
		c.ID = "cust-" + c.PhoneNormalized
	}
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	r.customers[c.ID] = c
	return nil
}

func (r *fakeRepository) Update(ctx context.Context, c *Customer) error {
	c.UpdatedAt = time.Now()
	r.customers[c.ID] = c
	return nil
}

func (r *fakeRepository) Delete(ctx context.Context, id string) error {
	if _, ok := r.customers[id]; !ok {
		return ErrCustomerNotFound
	}
	delete(r.customers, id)
	return nil
}

func (r *fakeRepository) List(ctx context.Context, filter CustomerFilter) (int64, []Customer, error) {
	var list []Customer
	for _, c := range r.customers {
		list = append(list, *c)
	}
	return int64(len(list)), list, nil
}

func (r *fakeRepository) CreateOTP(ctx context.Context, otp *CustomerOTP) error {
	r.otpCount++
	otp.ID = string(rune(r.otpCount))
	r.otps[otp.ID] = otp
	return nil
}

func (r *fakeRepository) FindLatestOTP(ctx context.Context, phoneNormalized string) (*CustomerOTP, error) {
	var latest *CustomerOTP
	for _, o := range r.otps {
		if o.PhoneNormalized == phoneNormalized && !o.Verified {
			if latest == nil || o.CreatedAt.After(latest.CreatedAt) {
				latest = o
			}
		}
	}
	if latest == nil {
		return nil, ErrOTPInvalid
	}
	return latest, nil
}

func (r *fakeRepository) CountRecentOTPs(ctx context.Context, phoneNormalized string, since time.Time) (int64, error) {
	var count int64
	for _, o := range r.otps {
		if o.PhoneNormalized == phoneNormalized && o.CreatedAt.After(since) {
			count++
		}
	}
	return count, nil
}

func (r *fakeRepository) IncrementOTPAttempts(ctx context.Context, otpID string) error {
	if o, ok := r.otps[otpID]; ok {
		o.Attempts++
	}
	return nil
}

func (r *fakeRepository) MarkOTPVerified(ctx context.Context, otpID string) error {
	if o, ok := r.otps[otpID]; ok {
		o.Verified = true
	}
	return nil
}

// --- Service Tests ---

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		err      error
	}{
		{"01712345678", "+8801712345678", nil},
		{"+8801912345678", "+8801912345678", nil},
		{"8801512345678", "+8801512345678", nil},
		{" 013-1234-5678 ", "+8801312345678", nil},
		{"12345678", "", ErrInvalidPhone},
		{"", "", ErrPhoneRequired},
	}

	for _, tc := range tests {
		res, err := NormalizePhone(tc.input)
		if !errors.Is(err, tc.err) {
			t.Fatalf("NormalizePhone(%q) error = %v, expected %v", tc.input, err, tc.err)
		}
		if res != tc.expected {
			t.Fatalf("NormalizePhone(%q) = %q, expected %q", tc.input, res, tc.expected)
		}
	}
}

func TestOTPFlow(t *testing.T) {
	repo := newFakeRepository()
	sender := newFakeOTPSender()
	jwt, _ := auth.NewJWTManager("test-secret-key-must-be-long-enough-ok", time.Hour)
	svc := NewService(repo, sender, jwt)

	ctx := context.Background()
	phone := "01712345678"

	// 1. Request OTP
	err := svc.RequestOTP(ctx, RequestOTPRequest{Phone: phone})
	if err != nil {
		t.Fatalf("RequestOTP failed: %v", err)
	}

	normalized, _ := NormalizePhone(phone)
	otpCode := sender.sent[normalized]
	if len(otpCode) != 6 {
		t.Fatalf("expected 6-digit OTP code, got %q", otpCode)
	}

	// 2. Verify with wrong OTP
	_, err = svc.VerifyOTP(ctx, VerifyOTPRequest{Phone: phone, OTP: "000000"})
	if !errors.Is(err, ErrOTPInvalid) {
		t.Fatalf("expected ErrOTPInvalid, got %v", err)
	}

	// 3. Verify with correct OTP
	resp, err := svc.VerifyOTP(ctx, VerifyOTPRequest{Phone: phone, OTP: otpCode})
	if err != nil {
		t.Fatalf("VerifyOTP failed: %v", err)
	}

	if resp.Token == "" {
		t.Fatal("expected JWT token in response")
	}

	if resp.Customer.PhoneNormalized != normalized {
		t.Fatalf("expected phone %q, got %q", normalized, resp.Customer.PhoneNormalized)
	}

	payload, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal auth response: %v", err)
	}
	for _, internalField := range []string{"notes", "failed_delivery_count", "successful_order_count"} {
		if strings.Contains(string(payload), `"`+internalField+`"`) {
			t.Fatalf("customer auth response exposed internal field %q: %s", internalField, payload)
		}
	}
}

func TestPhoneOTPDisabled(t *testing.T) {
	repo := newFakeRepository()
	sender := newFakeOTPSender()
	jwt, _ := auth.NewJWTManager("test-secret-key-must-be-long-enough-ok", time.Hour)
	svc := NewService(repo, sender, jwt, WithPhoneOTPEnabled(false))

	capabilities := svc.AuthCapabilities()
	if capabilities.PhoneOTPEnabled {
		t.Fatal("expected phone OTP capability to be disabled")
	}
	if err := svc.RequestOTP(context.Background(), RequestOTPRequest{Phone: "01712345678"}); !errors.Is(err, ErrPhoneOTPUnavailable) {
		t.Fatalf("expected unavailable request error, got %v", err)
	}
	if _, err := svc.VerifyOTP(context.Background(), VerifyOTPRequest{Phone: "01712345678", OTP: "123456"}); !errors.Is(err, ErrPhoneOTPUnavailable) {
		t.Fatalf("expected unavailable verify error, got %v", err)
	}
	if len(sender.sent) != 0 {
		t.Fatal("disabled phone OTP must not invoke the sender")
	}
}

func TestOTPRateLimiting(t *testing.T) {
	repo := newFakeRepository()
	sender := newFakeOTPSender()
	jwt, _ := auth.NewJWTManager("test-secret-key-must-be-long-enough-ok", time.Hour)
	svc := NewService(repo, sender, jwt)

	ctx := context.Background()
	phone := "01712345678"

	// Request up to limit
	for i := 0; i < OTPRateLimitMax; i++ {
		err := svc.RequestOTP(ctx, RequestOTPRequest{Phone: phone})
		if err != nil {
			t.Fatalf("RequestOTP #%d failed: %v", i+1, err)
		}
	}

	// Next request should trigger rate limit
	err := svc.RequestOTP(ctx, RequestOTPRequest{Phone: phone})
	if !errors.Is(err, ErrOTPRateLimited) {
		t.Fatalf("expected ErrOTPRateLimited, got %v", err)
	}
}

func TestOTPMaxAttempts(t *testing.T) {
	repo := newFakeRepository()
	sender := newFakeOTPSender()
	jwt, _ := auth.NewJWTManager("test-secret-key-must-be-long-enough-ok", time.Hour)
	svc := NewService(repo, sender, jwt)

	ctx := context.Background()
	phone := "01712345678"

	_ = svc.RequestOTP(ctx, RequestOTPRequest{Phone: phone})

	// Guess wrong multiple times
	for i := 0; i < OTPMaxAttempts; i++ {
		_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{Phone: phone, OTP: "000000"})
		if !errors.Is(err, ErrOTPInvalid) {
			t.Fatalf("expected ErrOTPInvalid, got %v", err)
		}
	}

	// Next guess should trigger max attempts limit
	_, err := svc.VerifyOTP(ctx, VerifyOTPRequest{Phone: phone, OTP: "000000"})
	if !errors.Is(err, ErrOTPMaxAttempts) {
		t.Fatalf("expected ErrOTPMaxAttempts, got %v", err)
	}
}
