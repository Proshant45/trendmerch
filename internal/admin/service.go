package admin

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Me(ctx context.Context, userID string) (*UserResponse, error)
	CreateUser(ctx context.Context, actor Actor, req CreateUserRequest) (*UserResponse, error)
	GetUser(ctx context.Context, actor Actor, id string) (*UserResponse, error)
	ListUsers(ctx context.Context, actor Actor, filter UserFilter) ([]UserResponse, error)
	UpdateUser(ctx context.Context, actor Actor, id string, req UpdateUserRequest) (*UserResponse, error)
	UpdateUserPassword(ctx context.Context, actor Actor, id string, req UpdateUserPasswordRequest) error
	DeleteUser(ctx context.Context, actor Actor, id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Me(ctx context.Context, userID string) (*UserResponse, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.Status != UserStatusActive {
		return nil, ErrUserInactive
	}
	resp := ToUserResponse(user)
	resp.Permissions, err = s.repo.ListPermissions(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s *service) CreateUser(ctx context.Context, actor Actor, req CreateUserRequest) (*UserResponse, error) {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrNameRequired
	}

	email := normalizeEmail(req.Email)
	if email == "" {
		return nil, ErrEmailRequired
	}

	password := strings.TrimSpace(req.Password)
	if err := validatePassword(password); err != nil {
		return nil, err
	}

	role := normalizeRole(req.Role)
	if !validRole(role) {
		return nil, ErrInvalidRole
	}

	status := normalizeStatus(req.Status)
	if status == "" {
		status = UserStatusActive
	}
	if !validStatus(status) {
		return nil, ErrInvalidStatus
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		Status:       status,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	resp := ToUserResponse(user)
	return &resp, nil
}

func (s *service) GetUser(ctx context.Context, actor Actor, id string) (*UserResponse, error) {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return nil, err
	}
	user, err := s.repo.FindByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	resp := ToUserResponse(user)
	return &resp, nil
}

func (s *service) ListUsers(ctx context.Context, actor Actor, filter UserFilter) ([]UserResponse, error) {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return nil, err
	}

	filter.Role = normalizeRole(filter.Role)
	if filter.Role != "" && !validRole(filter.Role) {
		return nil, ErrInvalidRole
	}
	filter.Status = normalizeStatus(filter.Status)
	if filter.Status != "" && !validStatus(filter.Status) {
		return nil, ErrInvalidStatus
	}

	users, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	resps := make([]UserResponse, len(users))
	for i := range users {
		resps[i] = ToUserResponse(&users[i])
	}
	return resps, nil
}

func (s *service) UpdateUser(ctx context.Context, actor Actor, id string, req UpdateUserRequest) (*UserResponse, error) {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return nil, err
	}

	user, err := s.repo.FindByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	revokeSessions := false

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, ErrNameRequired
		}
		user.Name = name
	}
	if req.Email != nil {
		email := normalizeEmail(*req.Email)
		if email == "" {
			return nil, ErrEmailRequired
		}
		revokeSessions = revokeSessions || email != user.Email
		user.Email = email
	}
	if req.Role != nil {
		role := normalizeRole(*req.Role)
		if !validRole(role) {
			return nil, ErrInvalidRole
		}
		if user.ID == actor.UserID && role != UserRoleAdmin {
			return nil, ErrSelfUpdateForbidden
		}
		revokeSessions = revokeSessions || role != user.Role
		user.Role = role
	}
	if req.Status != nil {
		status := normalizeStatus(*req.Status)
		if !validStatus(status) {
			return nil, ErrInvalidStatus
		}
		if user.ID == actor.UserID && status != UserStatusActive {
			return nil, ErrSelfUpdateForbidden
		}
		revokeSessions = revokeSessions || status != user.Status
		user.Status = status
	}
	if revokeSessions {
		user.AuthVersion++
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	resp := ToUserResponse(user)
	return &resp, nil
}

func (s *service) UpdateUserPassword(ctx context.Context, actor Actor, id string, req UpdateUserPasswordRequest) error {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return err
	}

	user, err := s.repo.FindByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return err
	}

	password := strings.TrimSpace(req.Password)
	if err := validatePassword(password); err != nil {
		return err
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return err
	}
	user.PasswordHash = passwordHash
	user.AuthVersion++

	return s.repo.Update(ctx, user)
}

func (s *service) DeleteUser(ctx context.Context, actor Actor, id string) error {
	if err := s.requireAdmin(ctx, actor); err != nil {
		return err
	}

	id = strings.TrimSpace(id)
	if actor.UserID == id {
		return ErrSelfUpdateForbidden
	}

	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	user.Status = UserStatusInactive
	user.AuthVersion++
	return s.repo.Update(ctx, user)
}

func (s *service) requireAdmin(ctx context.Context, actor Actor) error {
	actor.UserID = strings.TrimSpace(actor.UserID)
	if actor.UserID == "" || normalizeRole(actor.Role) != UserRoleAdmin {
		return ErrForbidden
	}

	user, err := s.repo.FindByID(ctx, actor.UserID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return ErrForbidden
		}
		return err
	}
	if user.Status != UserStatusActive {
		return ErrUserInactive
	}
	if user.Role != UserRoleAdmin {
		return ErrForbidden
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeRole(role string) string {
	return strings.ToLower(strings.TrimSpace(role))
}

func normalizeStatus(status string) string {
	return strings.ToLower(strings.TrimSpace(status))
}

func validRole(role string) bool {
	return role == UserRoleAdmin || role == UserRoleManager
}

func validStatus(status string) bool {
	return status == UserStatusActive || status == UserStatusInactive
}

func validatePassword(password string) error {
	if password == "" {
		return ErrPasswordRequired
	}
	if len(password) < 8 {
		return ErrPasswordTooShort
	}
	return nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
