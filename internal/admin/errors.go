package admin

import "errors"

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrUserInactive  = errors.New("user is inactive")
	ErrDuplicateUser = errors.New("user already exists")
)
