package admin

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrUserNotFound  = apperr.ErrNotFound
	ErrUserInactive  = apperr.ErrInactive
	ErrDuplicateUser = apperr.ErrDuplicateRecord
	ErrForbidden     = apperr.ErrForbidden
)

// Admin-specific errors.
var (
	ErrNameRequired        = errors.New("name is required")
	ErrEmailRequired       = errors.New("email is required")
	ErrPasswordRequired    = errors.New("password is required")
	ErrPasswordTooShort    = errors.New("password must be at least 8 characters")
	ErrInvalidRole         = errors.New("invalid role")
	ErrInvalidStatus       = errors.New("invalid status")
	ErrSelfUpdateForbidden = errors.New("cannot deactivate or demote your own account")
)
