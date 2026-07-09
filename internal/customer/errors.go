package customer

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrCustomerNotFound = apperr.ErrNotFound
)

// Customer-specific errors.
var (
	ErrInvalidPhone   = errors.New("invalid Bangladeshi phone number")
	ErrPhoneRequired  = errors.New("phone number is required")
	ErrOTPExpired     = errors.New("OTP has expired")
	ErrOTPMaxAttempts = errors.New("OTP maximum verification attempts exceeded")
	ErrOTPRateLimited = errors.New("too many OTP requests, please wait before trying again")
	ErrOTPInvalid     = errors.New("invalid OTP code")
)
