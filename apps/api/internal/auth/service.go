package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserStore interface {
	FindCredentialsByEmail(ctx context.Context, email string) (*UserCredentials, error)
	FindCredentialsByID(ctx context.Context, userID string) (*UserCredentials, error)
	MarkLogin(ctx context.Context, userID string, at time.Time) error
}

type CustomerPrincipalStore interface {
	FindCustomerPrincipal(ctx context.Context, customerID string) (Principal, bool, error)
}

type Service interface {
	Login(ctx context.Context, req LoginRequest) (*AuthResponse, error)
	ValidatePrincipal(ctx context.Context, claims Claims) (Claims, error)
}

func (s *service) ValidatePrincipal(ctx context.Context, claims Claims) (Claims, error) {
	if claims.Type != PrincipalTypeAdmin {
		if claims.Type != PrincipalTypeCustomer || s.customers == nil {
			return Claims{}, ErrUnauthorized
		}
		principal, active, err := s.customers.FindCustomerPrincipal(ctx, claims.UserID)
		if err != nil || !active || principal.AuthVersion != claims.AuthVersion {
			return Claims{}, ErrUnauthorized
		}
		claims.Email = principal.Email
		claims.Phone = principal.Phone
		return claims, nil
	}
	user, err := s.users.FindCredentialsByID(ctx, claims.UserID)
	if err != nil || !user.CanAuthenticate || user.AuthVersion != claims.AuthVersion {
		return Claims{}, ErrUnauthorized
	}
	claims.Email = user.Email
	claims.Role = user.Role
	return claims, nil
}

type service struct {
	users     UserStore
	customers CustomerPrincipalStore
	jwt       *JWTManager
}

func NewService(users UserStore, jwt *JWTManager, customers ...CustomerPrincipalStore) Service {
	s := &service{users: users, jwt: jwt}
	if len(customers) > 0 {
		s.customers = customers[0]
	}
	return s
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

	user, err := s.users.FindCredentialsByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !user.CanAuthenticate {
		return nil, ErrUserInactive
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}

	now := time.Now()
	if err := s.users.MarkLogin(ctx, user.ID, now); err != nil {
		return nil, err
	}
	user.LastLoginAt = &now

	token, err := s.jwt.Generate(user.Principal())
	if err != nil {
		return nil, err
	}
	return &AuthResponse{
		Token: token,
		User:  ToUserResponse(user),
	}, nil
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
