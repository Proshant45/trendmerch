package admin

import (
	"context"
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
	return s.repo.MarkLogin(ctx, userID, at)
}
