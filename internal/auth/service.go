package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Login(ctx context.Context, req LoginRequest) (*AuthResponse, error)
	Me(ctx context.Context, adminID string) (*AdminResponse, error)
}

type service struct {
	repo Repository
	jwt  *JWTManager
}

func NewService(repo Repository, jwt *JWTManager) Service {
	return &service{repo: repo, jwt: jwt}
}

func (s *service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	email := normalizeEmail(req.Email)
	password := strings.TrimSpace(req.Password)
	if email == "" {
		return nil, ErrEmailRequired
	}
	if password == "" {
		return nil, ErrPasswordRequired
	}

	admin, err := s.repo.GetAdminByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrAdminNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if admin.Status != AdminStatusActive {
		return nil, ErrAdminInactive
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}

	now := time.Now()
	if err := s.repo.MarkLogin(ctx, admin.ID, now); err != nil {
		return nil, err
	}
	admin.LastLoginAt = &now

	token, err := s.jwt.Generate(admin)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{
		Token: token,
		Admin: ToAdminResponse(admin),
	}, nil
}

func (s *service) Me(ctx context.Context, adminID string) (*AdminResponse, error) {
	admin, err := s.repo.GetAdminByID(ctx, adminID)
	if err != nil {
		return nil, err
	}
	if admin.Status != AdminStatusActive {
		return nil, ErrAdminInactive
	}
	resp := ToAdminResponse(admin)
	return &resp, nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
