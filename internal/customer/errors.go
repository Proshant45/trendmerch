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
	ErrInvalidPhone           = errors.New("invalid Bangladeshi phone number")
	ErrPhoneRequired          = errors.New("phone number is required")
	ErrOTPExpired             = errors.New("OTP has expired")
	ErrOTPMaxAttempts         = errors.New("OTP maximum verification attempts exceeded")
	ErrOTPRateLimited         = errors.New("too many OTP requests, please wait before trying again")
	ErrOTPInvalid             = errors.New("invalid OTP code")
	ErrEmailRequired          = errors.New("email is required")
	ErrNameRequired           = errors.New("name is required")
	ErrInvalidEmail           = errors.New("invalid email address")
	ErrPasswordInvalid        = errors.New("password must be between 8 and 72 bytes")
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrCustomerInactive       = errors.New("customer account is inactive")
	ErrDuplicateEmail         = errors.New("email is already registered")
	ErrDuplicatePhone         = errors.New("phone is already registered; use phone login")
	ErrEmailChangeUnsupported = errors.New("email changes are not supported for customer accounts")
	ErrChallengeNotFound      = errors.New("invalid or expired challenge")
	ErrResendCooldown         = errors.New("please wait before requesting another code")
	ErrResetTokenInvalid      = errors.New("invalid or expired reset token")
	ErrEmailDelivery          = errors.New("verification email could not be delivered")
	ErrPhoneOTPUnavailable    = errors.New("phone OTP login is unavailable")
)
