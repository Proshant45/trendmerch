package admin

import (
	"context"
	"errors"
	"time"

	"trendmerch-api/internal/auth"
)

type authUserStore struct {
	repo Repository
}

func NewAuthUserStore(repo Repository) auth.UserStore {
	return &authUserStore{repo: repo}
}

func (s *authUserStore) FindCredentialsByEmail(ctx context.Context, email string) (*auth.UserCredentials, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, auth.ErrUserNotFound
		}
		return nil, err
	}
	return &auth.UserCredentials{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		PasswordHash:    user.PasswordHash,
		Role:            user.Role,
		Status:          user.Status,
		LastLoginAt:     user.LastLoginAt,
		CanAuthenticate: user.Status == UserStatusActive,
	}, nil
}

func (s *authUserStore) MarkLogin(ctx context.Context, userID string, at time.Time) error {
	if err := s.repo.MarkLogin(ctx, userID, at); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return auth.ErrUserNotFound
		}
		return err
	}
	return nil
}
