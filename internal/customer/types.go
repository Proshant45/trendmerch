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
	ID                   string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name                 string    `gorm:"type:text" json:"name,omitempty"`
	PhoneRaw             string    `gorm:"type:text;not null" json:"phone_raw"`
	PhoneNormalized      string    `gorm:"type:text;uniqueIndex;not null" json:"phone_normalized"`
	Email                string    `gorm:"type:text" json:"email,omitempty"`
	DefaultDistrict      string    `gorm:"type:text" json:"default_district,omitempty"`
	DefaultArea          string    `gorm:"type:text" json:"default_area,omitempty"`
	DefaultAddress       string    `gorm:"type:text" json:"default_address,omitempty"`
	FailedDeliveryCount  int       `gorm:"not null;default:0" json:"failed_delivery_count"`
	SuccessfulOrderCount int       `gorm:"not null;default:0" json:"successful_order_count"`
	Notes                string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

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
	Phone string `json:"phone" binding:"required"`
}

type VerifyOTPRequest struct {
	Phone string `json:"phone" binding:"required"`
	OTP   string `json:"otp" binding:"required"`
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
	Token    string                  `json:"token"`
	Customer CustomerProfileResponse `json:"customer"`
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
