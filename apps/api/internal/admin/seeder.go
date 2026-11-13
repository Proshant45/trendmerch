package admin

import (
	"context"
	"errors"
)

type seedUser struct {
	Name     string
	Email    string
	Password string
	Role     string
}

var defaultSeedUsers = []seedUser{
	{
		Name:     "Admin User",
		Email:    "admin@example.com",
		Password: "SecurePass123",
		Role:     UserRoleAdmin,
	},
	{
		Name:     "Manager User",
		Email:    "manager@example.com",
		Password: "SecurePass123",
		Role:     UserRoleManager,
	},
}

func SeedDefaultUsers(ctx context.Context, repo Repository) error {
	for _, seed := range defaultSeedUsers {
		email := normalizeEmail(seed.Email)
		if _, err := repo.FindByEmail(ctx, email); err == nil {
			continue
		} else if !errors.Is(err, ErrUserNotFound) {
			return err
		}

		passwordHash, err := hashPassword(seed.Password)
		if err != nil {
			return err
		}

		if err := repo.Create(ctx, &User{
			Name:         seed.Name,
			Email:        email,
			PasswordHash: passwordHash,
			Role:         seed.Role,
			Status:       UserStatusActive,
		}); err != nil {
			return err
		}
	}
	return nil
}
