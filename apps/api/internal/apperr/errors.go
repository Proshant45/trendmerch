package apperr

import "errors"

// Shared sentinel errors used across domain packages.
// Using common errors avoids duplication and eliminates
// the need for error translation in adapters.
var (
	ErrNotFound           = errors.New("not found")
	ErrDuplicateRecord    = errors.New("duplicate record")
	ErrInactive           = errors.New("inactive")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
)
