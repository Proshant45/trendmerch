package customer

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"trendmerch-api/internal/auth"
)

const (
	normalSessionTTL   = 24 * time.Hour
	rememberSessionTTL = 30 * 24 * time.Hour
	resetSessionTTL    = 10 * time.Minute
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
	Register(ctx context.Context, req RegisterRequest) (*ChallengeResponse, error)
	VerifyRegistration(ctx context.Context, req ChallengeRequest) (*CustomerAuthResponse, error)
	ResendRegistration(ctx context.Context, req ResendRequest) (*ChallengeResponse, error)
	Login(ctx context.Context, req CustomerLoginRequest) (*CustomerAuthResponse, error)
	RequestPasswordReset(ctx context.Context, req PasswordResetRequest) (*ChallengeResponse, error)
	VerifyPasswordReset(ctx context.Context, req ChallengeRequest) (*ResetTokenResponse, error)
	CompletePasswordReset(ctx context.Context, req PasswordResetCompleteRequest) (*CustomerAuthResponse, error)
	AuthCapabilities() AuthCapabilitiesResponse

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
	repo              Repository
	otpSender         OTPSender
	jwt               *auth.JWTManager
	authRepo          AuthRepository
	emailSender       EmailSender
	otpPepper         []byte
	dummyPasswordHash []byte
	phoneOTPEnabled   bool
}

type ServiceOption func(*service)

func WithEmailAuth(sender EmailSender, otpPepper string) ServiceOption {
	return func(s *service) { s.emailSender = sender; s.otpPepper = []byte(otpPepper) }
}

func WithPhoneOTPEnabled(enabled bool) ServiceOption {
	return func(s *service) { s.phoneOTPEnabled = enabled }
}

func NewService(repo Repository, otpSender OTPSender, jwt *auth.JWTManager, options ...ServiceOption) Service {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("trendmerch-dummy-password"), bcrypt.DefaultCost)
	s := &service{
		repo:              repo,
		otpSender:         otpSender,
		jwt:               jwt,
		dummyPasswordHash: dummy,
		phoneOTPEnabled:   true,
	}
	if secure, ok := repo.(AuthRepository); ok {
		s.authRepo = secure
	}
	for _, option := range options {
		option(s)
	}
	return s
}

func (s *service) AuthCapabilities() AuthCapabilitiesResponse {
	return AuthCapabilitiesResponse{EmailPasswordEnabled: s.emailSender != nil && len(s.otpPepper) > 0, PhoneOTPEnabled: s.phoneOTPEnabled}
}

// --- Customer Auth ---

func (s *service) RequestOTP(ctx context.Context, req RequestOTPRequest) error {
	if !s.phoneOTPEnabled {
		return ErrPhoneOTPUnavailable
	}
	normalized, err := NormalizePhone(req.Phone)
	if err != nil {
		return err
	}

	if s.authRepo != nil {
		if len(s.otpPepper) == 0 {
			return ErrEmailDelivery
		}
		return s.requestPhoneChallenge(ctx, normalized, req.RequestIP)
	}

	// Legacy fallback retained for isolated module test doubles.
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
	if !s.phoneOTPEnabled {
		return nil, ErrPhoneOTPUnavailable
	}
	normalized, err := NormalizePhone(req.Phone)
	if err != nil {
		return nil, err
	}

	code := strings.TrimSpace(req.OTP)
	if code == "" {
		return nil, ErrOTPInvalid
	}
	if s.authRepo != nil {
		if len(s.otpPepper) == 0 {
			return nil, ErrEmailDelivery
		}
		challenge, err := s.authRepo.GetLatestChallenge(ctx, normalized, "phone_login")
		if err != nil {
			return nil, ErrOTPInvalid
		}
		cust, err := s.authRepo.AuthenticatePhone(ctx, challenge.ID, digestSecret(s.otpPepper, "phone_login", normalized, code), time.Now())
		if err != nil {
			return nil, err
		}
		return s.issueSession(cust, normalSessionTTL)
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
		Token:     token,
		ExpiresAt: time.Now().Add(normalSessionTTL),
		Customer:  ToCustomerProfileResponse(cust),
	}, nil
}

func (s *service) Register(ctx context.Context, req RegisterRequest) (*ChallengeResponse, error) {
	if s.authRepo == nil || s.emailSender == nil || len(s.otpPepper) == 0 {
		return nil, ErrEmailDelivery
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrNameRequired
	}
	email, err := NormalizeEmail(req.Email)
	if err != nil {
		return nil, err
	}
	phone, err := NormalizePhone(req.Phone)
	if err != nil {
		return nil, err
	}
	if err := ValidatePassword(req.Password); err != nil {
		return nil, err
	}
	if err := s.checkChallengeRate(ctx, email, req.RequestIP); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	registration := &CustomerRegistration{Name: name, Email: strings.TrimSpace(req.Email), EmailNormalized: email, PhoneRaw: strings.TrimSpace(req.Phone), PhoneNormalized: phone, PasswordHash: string(hash), ExpiresAt: now.Add(15 * time.Minute), CreatedAt: now, UpdatedAt: now}
	if err := s.authRepo.SavePendingRegistration(ctx, registration); err != nil {
		return nil, err
	}
	if previous, err := s.authRepo.GetLatestChallenge(ctx, email, "registration"); err == nil {
		_ = s.authRepo.InvalidateChallenge(ctx, previous.ID, now)
	}
	return s.createEmailChallenge(ctx, "registration", email, name, req.RequestIP, nil, &registration.ID)
}

func (s *service) VerifyRegistration(ctx context.Context, req ChallengeRequest) (*CustomerAuthResponse, error) {
	challenge, err := s.authRepo.GetChallenge(ctx, req.ChallengeID, "registration")
	if err != nil {
		return nil, err
	}
	digest := digestSecret(s.otpPepper, "registration", challenge.DestinationNormalized, strings.TrimSpace(req.OTP))
	customer, err := s.authRepo.ActivateRegistration(ctx, req.ChallengeID, digest, time.Now())
	if err != nil {
		return nil, err
	}
	return s.issueSession(customer, normalSessionTTL)
}

func (s *service) ResendRegistration(ctx context.Context, req ResendRequest) (*ChallengeResponse, error) {
	challenge, err := s.authRepo.GetChallenge(ctx, req.ChallengeID, "registration")
	if err != nil {
		return nil, err
	}
	if time.Now().Before(challenge.ResendAvailableAt) {
		return nil, ErrResendCooldown
	}
	if challenge.RegistrationID == nil {
		return nil, ErrChallengeNotFound
	}
	if err := s.checkChallengeRate(ctx, challenge.DestinationNormalized, req.RequestIP); err != nil {
		return nil, err
	}
	registration, err := s.authRepo.FindRegistration(ctx, *challenge.RegistrationID)
	if err != nil {
		return nil, err
	}
	if err := s.authRepo.InvalidateChallenge(ctx, challenge.ID, time.Now()); err != nil {
		return nil, err
	}
	return s.createEmailChallenge(ctx, "registration", registration.EmailNormalized, registration.Name, req.RequestIP, nil, &registration.ID)
}

func (s *service) Login(ctx context.Context, req CustomerLoginRequest) (*CustomerAuthResponse, error) {
	email, err := NormalizeEmail(req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	customer, err := s.authRepo.FindByEmail(ctx, email)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(s.dummyPasswordHash, []byte(req.Password))
		if errors.Is(err, ErrCustomerNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if customer.PasswordHash == nil || customer.EmailVerifiedAt == nil || customer.AuthStatus != "active" || bcrypt.CompareHashAndPassword([]byte(*customer.PasswordHash), []byte(req.Password)) != nil {
		return nil, ErrInvalidCredentials
	}
	now := time.Now()
	if err := s.authRepo.MarkCustomerLogin(ctx, customer.ID, now); err != nil {
		return nil, err
	}
	customer.LastLoginAt = &now
	ttl := normalSessionTTL
	if req.RememberMe {
		ttl = rememberSessionTTL
	}
	return s.issueSession(customer, ttl)
}

func (s *service) RequestPasswordReset(ctx context.Context, req PasswordResetRequest) (*ChallengeResponse, error) {
	email, err := NormalizeEmail(req.Email)
	if err != nil {
		return nil, err
	}
	customer, findErr := s.authRepo.FindByEmail(ctx, email)
	if findErr != nil && !errors.Is(findErr, ErrCustomerNotFound) {
		return nil, findErr
	}
	decoy := findErr != nil || customer.AuthStatus != "active" || customer.EmailVerifiedAt == nil || customer.PasswordHash == nil
	var customerID *string
	name := "customer"
	if !decoy {
		customerID = &customer.ID
		name = customer.Name
	}
	resp, err := s.createEmailChallenge(ctx, "password_reset", email, name, req.RequestIP, customerID, nil)
	if errors.Is(err, ErrEmailDelivery) {
		// Preserve the same public result for existing and unknown accounts.
		return resp, nil
	}
	return resp, err
}

func (s *service) VerifyPasswordReset(ctx context.Context, req ChallengeRequest) (*ResetTokenResponse, error) {
	challenge, err := s.authRepo.GetChallenge(ctx, req.ChallengeID, "password_reset")
	if err != nil {
		return nil, err
	}
	digest := digestSecret(s.otpPepper, "password_reset", challenge.DestinationNormalized, strings.TrimSpace(req.OTP))
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	token := opaqueToken(raw)
	expiresAt := time.Now().Add(resetSessionTTL)
	if err := s.authRepo.CreateResetSession(ctx, req.ChallengeID, digest, digestToken(s.otpPepper, token), expiresAt, time.Now()); err != nil {
		return nil, err
	}
	return &ResetTokenResponse{ResetToken: token, ExpiresAt: expiresAt}, nil
}

func (s *service) CompletePasswordReset(ctx context.Context, req PasswordResetCompleteRequest) (*CustomerAuthResponse, error) {
	if err := ValidatePassword(req.Password); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	customer, err := s.authRepo.CompletePasswordReset(ctx, digestToken(s.otpPepper, req.ResetToken), string(hash), time.Now())
	if err != nil {
		return nil, err
	}
	return s.issueSession(customer, normalSessionTTL)
}

func (s *service) createEmailChallenge(ctx context.Context, purpose, destination, name, requestIP string, customerID, registrationID *string) (*ChallengeResponse, error) {
	if err := s.checkChallengeRate(ctx, destination, requestIP); err != nil {
		return nil, err
	}
	code, err := GenerateOTP()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	challenge := &AuthChallenge{CustomerID: customerID, RegistrationID: registrationID, DestinationNormalized: destination, Purpose: purpose, CodeDigest: digestSecret(s.otpPepper, purpose, destination, code), Attempts: 0, MaxAttempts: OTPMaxAttempts, ExpiresAt: now.Add(5 * time.Minute), ResendAvailableAt: now.Add(time.Minute), Decoy: customerID == nil && registrationID == nil, CreatedAt: now}
	if requestIP != "" {
		challenge.RequestIP = &requestIP
	}
	if err := s.authRepo.CreateChallenge(ctx, challenge); err != nil {
		return nil, err
	}
	if !challenge.Decoy {
		if purpose == "registration" {
			err = s.emailSender.SendRegistrationOTP(ctx, destination, name, code)
		} else {
			err = s.emailSender.SendPasswordResetOTP(ctx, destination, name, code)
		}
		if err != nil {
			slog.Warn("customer authentication email delivery failed", "purpose", purpose)
			_ = s.authRepo.InvalidateChallenge(ctx, challenge.ID, time.Now())
			return &ChallengeResponse{ChallengeID: challenge.ID, ExpiresAt: challenge.ExpiresAt, ResendAvailableAt: challenge.ResendAvailableAt}, ErrEmailDelivery
		}
	}
	return &ChallengeResponse{ChallengeID: challenge.ID, ExpiresAt: challenge.ExpiresAt, ResendAvailableAt: challenge.ResendAvailableAt}, nil
}

func (s *service) requestPhoneChallenge(ctx context.Context, phone, requestIP string) error {
	if err := s.checkChallengeRate(ctx, phone, requestIP); err != nil {
		return err
	}
	code, err := GenerateOTP()
	if err != nil {
		return err
	}
	customer, findErr := s.repo.FindByPhone(ctx, phone)
	var customerID *string
	decoy := true
	if findErr == nil && customer.AuthStatus == "active" {
		customerID = &customer.ID
		decoy = false
	}
	now := time.Now()
	challenge := &AuthChallenge{CustomerID: customerID, DestinationNormalized: phone, Purpose: "phone_login", CodeDigest: digestSecret(s.otpPepper, "phone_login", phone, code), Attempts: 0, MaxAttempts: OTPMaxAttempts, ExpiresAt: now.Add(5 * time.Minute), ResendAvailableAt: now.Add(time.Minute), Decoy: decoy, CreatedAt: now}
	if err := s.authRepo.CreateChallenge(ctx, challenge); err != nil {
		return err
	}
	if !decoy {
		return s.otpSender.Send(phone, code)
	}
	return nil
}

func (s *service) checkChallengeRate(ctx context.Context, destination, requestIP string) error {
	destinationCount, ipCount, err := s.authRepo.CountChallenges(ctx, destination, requestIP, time.Now().Add(-10*time.Minute))
	if err != nil {
		return err
	}
	if destinationCount >= 3 || ipCount >= 20 {
		return ErrOTPRateLimited
	}
	return nil
}

func (s *service) issueSession(customer *Customer, ttl time.Duration) (*CustomerAuthResponse, error) {
	email := ""
	if customer.EmailNormalized != nil {
		email = *customer.EmailNormalized
	}
	expiresAt := time.Now().Add(ttl)
	token, err := s.jwt.GenerateFor(auth.Principal{UserID: customer.ID, Email: email, Phone: customer.PhoneNormalized, Type: auth.PrincipalTypeCustomer, AuthVersion: customer.AuthVersion}, ttl)
	if err != nil {
		return nil, err
	}
	return &CustomerAuthResponse{Token: token, ExpiresAt: expiresAt, Customer: ToCustomerProfileResponse(customer)}, nil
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
		return nil, ErrEmailChangeUnsupported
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
		normalized, err := NormalizeEmail(*req.Email)
		if err != nil {
			return nil, err
		}
		if c.PasswordHash != nil && (c.EmailNormalized == nil || *c.EmailNormalized != normalized) {
			return nil, ErrEmailChangeUnsupported
		}
		c.Email = strings.TrimSpace(*req.Email)
		c.EmailNormalized = &normalized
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
