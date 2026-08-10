package customer

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- OTP Constants ---

const (
	OTPLength          = 6
	OTPExpiryMinutes   = 5
	OTPMaxAttempts     = 3
	OTPRateLimitWindow = 10 * time.Minute
	OTPRateLimitMax    = 3
)

// --- GORM Models ---

type Customer struct {
	ID                   string     `gorm:"type:uuid;primaryKey" json:"id"`
	Name                 string     `gorm:"type:text" json:"name,omitempty"`
	PhoneRaw             string     `gorm:"type:text;not null" json:"phone_raw"`
	PhoneNormalized      string     `gorm:"type:text;uniqueIndex;not null" json:"phone_normalized"`
	Email                string     `gorm:"type:text" json:"email,omitempty"`
	EmailNormalized      *string    `gorm:"type:text" json:"-"`
	PasswordHash         *string    `gorm:"type:text" json:"-"`
	EmailVerifiedAt      *time.Time `json:"email_verified_at,omitempty"`
	LastLoginAt          *time.Time `json:"last_login_at,omitempty"`
	AuthStatus           string     `gorm:"type:text;not null;default:active" json:"auth_status"`
	AuthVersion          int64      `gorm:"not null;default:1" json:"-"`
	DefaultDistrict      string     `gorm:"type:text" json:"default_district,omitempty"`
	DefaultArea          string     `gorm:"type:text" json:"default_area,omitempty"`
	DefaultAddress       string     `gorm:"type:text" json:"default_address,omitempty"`
	FailedDeliveryCount  int        `gorm:"not null;default:0" json:"failed_delivery_count"`
	SuccessfulOrderCount int        `gorm:"not null;default:0" json:"successful_order_count"`
	Notes                string     `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type CustomerRegistration struct {
	ID                                                                    string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name, Email, EmailNormalized, PhoneRaw, PhoneNormalized, PasswordHash string
	ExpiresAt                                                             time.Time
	CompletedAt                                                           *time.Time
	CreatedAt, UpdatedAt                                                  time.Time
}

func (CustomerRegistration) TableName() string { return "customer_registrations" }

type AuthChallenge struct {
	ID                             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CustomerID, RegistrationID     *string
	DestinationNormalized, Purpose string
	CodeDigest                     []byte
	RequestIP                      *string
	Attempts, MaxAttempts          int
	ExpiresAt, ResendAvailableAt   time.Time
	ConsumedAt, InvalidatedAt      *time.Time
	Decoy                          bool
	CreatedAt                      time.Time
}

func (AuthChallenge) TableName() string { return "customer_auth_challenges" }

type PasswordResetSession struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CustomerID  string
	TokenDigest []byte
	ExpiresAt   time.Time
	ConsumedAt  *time.Time
	CreatedAt   time.Time
}

func (PasswordResetSession) TableName() string { return "customer_password_reset_sessions" }

func (Customer) TableName() string { return "customers" }

func (c *Customer) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		c.ID = id.String()
	}
	return nil
}

type CustomerOTP struct {
	ID              string    `gorm:"type:uuid;primaryKey" json:"id"`
	PhoneNormalized string    `gorm:"type:text;not null" json:"phone_normalized"`
	OTPCode         string    `gorm:"type:text;not null" json:"otp_code"`
	ExpiresAt       time.Time `gorm:"not null" json:"expires_at"`
	Attempts        int       `gorm:"not null;default:0" json:"attempts"`
	Verified        bool      `gorm:"not null;default:false" json:"verified"`
	CreatedAt       time.Time `json:"created_at"`
}

func (CustomerOTP) TableName() string { return "customer_otps" }

func (o *CustomerOTP) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		o.ID = id.String()
	}
	return nil
}

// --- Phone Normalization ---

// bdPhoneRegex normalizes Bangladeshi mobile numbers.
// Capture group contains the 11-digit mobile number starting with 013-019.
var bdPhoneRegex = regexp.MustCompile(`^(?:\+88|88)?(01[3-9]\d{8})$`)

// NormalizePhone normalizes a raw Bangladesh phone number to +8801XXXXXXXXX format.
func NormalizePhone(phone string) (string, error) {
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(phone))
	if cleaned == "" {
		return "", ErrPhoneRequired
	}
	matches := bdPhoneRegex.FindStringSubmatch(cleaned)
	if len(matches) < 2 {
		return "", ErrInvalidPhone
	}
	return "+88" + matches[1], nil
}

// --- Request DTOs ---

type RequestOTPRequest struct {
	Phone     string `json:"phone" binding:"required"`
	RequestIP string `json:"-"`
}

type VerifyOTPRequest struct {
	Phone string `json:"phone" binding:"required"`
	OTP   string `json:"otp" binding:"required"`
}

type RegisterRequest struct {
	Name      string `json:"name" binding:"required"`
	Email     string `json:"email" binding:"required"`
	Phone     string `json:"phone" binding:"required"`
	Password  string `json:"password" binding:"required"`
	RequestIP string `json:"-"`
}

type ChallengeRequest struct {
	ChallengeID string `json:"challenge_id"`
	OTP         string `json:"otp" binding:"required"`
}

type ResendRequest struct {
	ChallengeID string `json:"challenge_id"`
	RequestIP   string `json:"-"`
}

type CustomerLoginRequest struct {
	Email      string `json:"email" binding:"required"`
	Password   string `json:"password" binding:"required"`
	RememberMe bool   `json:"remember_me"`
}

type PasswordResetRequest struct {
	Email     string `json:"email" binding:"required"`
	RequestIP string `json:"-"`
}

type PasswordResetCompleteRequest struct {
	ResetToken string `json:"reset_token"`
	Password   string `json:"password" binding:"required"`
}

type AuthCapabilitiesResponse struct {
	EmailPasswordEnabled bool `json:"email_password_enabled"`
	PhoneOTPEnabled      bool `json:"phone_otp_enabled"`
}

type UpdateProfileRequest struct {
	Name            *string `json:"name,omitempty"`
	Email           *string `json:"email,omitempty"`
	DefaultDistrict *string `json:"default_district,omitempty"`
	DefaultArea     *string `json:"default_area,omitempty"`
	DefaultAddress  *string `json:"default_address,omitempty"`
}

type AdminUpdateCustomerRequest struct {
	Name            *string `json:"name,omitempty"`
	Email           *string `json:"email,omitempty"`
	DefaultDistrict *string `json:"default_district,omitempty"`
	DefaultArea     *string `json:"default_area,omitempty"`
	DefaultAddress  *string `json:"default_address,omitempty"`
	Notes           *string `json:"notes,omitempty"`
}

type CustomerFilter struct {
	Search string
	Page   int
	Limit  int
}

// --- Response DTOs ---

type CustomerResponse struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	PhoneNormalized      string    `json:"phone_normalized"`
	Email                string    `json:"email"`
	DefaultDistrict      string    `json:"default_district"`
	DefaultArea          string    `json:"default_area"`
	DefaultAddress       string    `json:"default_address"`
	FailedDeliveryCount  int       `json:"failed_delivery_count"`
	SuccessfulOrderCount int       `json:"successful_order_count"`
	Notes                string    `json:"notes"`
	CreatedAt            time.Time `json:"created_at"`
}

type CustomerProfileResponse struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	PhoneNormalized string    `json:"phone_normalized"`
	Email           string    `json:"email"`
	DefaultDistrict string    `json:"default_district"`
	DefaultArea     string    `json:"default_area"`
	DefaultAddress  string    `json:"default_address"`
	CreatedAt       time.Time `json:"created_at"`
}

type CustomerAuthResponse struct {
	Token     string                  `json:"token"`
	ExpiresAt time.Time               `json:"expires_at"`
	Customer  CustomerProfileResponse `json:"customer"`
}

type ChallengeResponse struct {
	ChallengeID       string    `json:"challenge_id"`
	ExpiresAt         time.Time `json:"expires_at"`
	ResendAvailableAt time.Time `json:"resend_available_at"`
}

type ResetTokenResponse struct {
	ResetToken string    `json:"reset_token"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type CustomerListResponse struct {
	Total int64              `json:"total"`
	Page  int                `json:"page"`
	Limit int                `json:"limit"`
	Data  []CustomerResponse `json:"data"`
}

// --- Conversion Helpers ---

func ToCustomerResponse(c *Customer) CustomerResponse {
	return CustomerResponse{
		ID:                   c.ID,
		Name:                 c.Name,
		PhoneNormalized:      c.PhoneNormalized,
		Email:                c.Email,
		DefaultDistrict:      c.DefaultDistrict,
		DefaultArea:          c.DefaultArea,
		DefaultAddress:       c.DefaultAddress,
		FailedDeliveryCount:  c.FailedDeliveryCount,
		SuccessfulOrderCount: c.SuccessfulOrderCount,
		Notes:                c.Notes,
		CreatedAt:            c.CreatedAt,
	}
}

func ToCustomerProfileResponse(c *Customer) CustomerProfileResponse {
	return CustomerProfileResponse{
		ID:              c.ID,
		Name:            c.Name,
		PhoneNormalized: c.PhoneNormalized,
		Email:           c.Email,
		DefaultDistrict: c.DefaultDistrict,
		DefaultArea:     c.DefaultArea,
		DefaultAddress:  c.DefaultAddress,
		CreatedAt:       c.CreatedAt,
	}
}
