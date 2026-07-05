package auth

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAdminNotFound      = errors.New("admin user not found")
	ErrAdminInactive      = errors.New("admin user is inactive")
	ErrEmailRequired      = errors.New("email is required")
	ErrPasswordRequired   = errors.New("password is required")
	ErrJWTSecretRequired  = errors.New("jwt secret is required")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrDuplicateAdmin     = errors.New("admin user already exists")
)
