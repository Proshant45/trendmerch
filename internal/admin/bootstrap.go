package admin

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

// BootstrapAdmin creates an active administrator using the same repository path
// that grants normal staff permissions. It never changes an existing account.
func BootstrapAdmin(ctx context.Context, repo Repository, name, email, password string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrNameRequired
	}
	email = normalizeEmail(email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return fmt.Errorf("a valid admin email address is required")
	}
	// Match the staff login and password-change normalization.
	password = strings.TrimSpace(password)
	if err := validatePassword(password); err != nil {
		return err
	}
	if _, err := repo.FindByEmail(ctx, email); err == nil {
		return ErrDuplicateUser
	} else if !errors.Is(err, ErrUserNotFound) {
		return err
	}
	passwordHash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return repo.Create(ctx, &User{
		Name: name, Email: email, PasswordHash: passwordHash,
		Role: UserRoleAdmin, Status: UserStatusActive,
	})
}
