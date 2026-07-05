package admin

import "trendmerch-api/internal/apperr"

// Aliases to shared sentinel errors.
var (
	ErrUserNotFound  = apperr.ErrNotFound
	ErrUserInactive  = apperr.ErrInactive
	ErrDuplicateUser = apperr.ErrDuplicateRecord
)
