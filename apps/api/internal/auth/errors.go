package auth

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrInvalidCredentials = apperr.ErrInvalidCredentials
	ErrUserNotFound       = apperr.ErrNotFound
	ErrUserInactive       = apperr.ErrInactive
	ErrUnauthorized       = apperr.ErrUnauthorized
	ErrForbidden          = apperr.ErrForbidden
)

// Auth-specific errors that don't belong in the shared package.
var (
	ErrEmailRequired     = errors.New("email is required")
	ErrPasswordRequired  = errors.New("password is required")
	ErrJWTSecretRequired = errors.New("jwt secret is required")
)
