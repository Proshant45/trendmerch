package auth

import "time"

// PrincipalType distinguishes admin and customer tokens.
const (
	PrincipalTypeAdmin    = "admin"
	PrincipalTypeCustomer = "customer"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

type UserResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

type Claims struct {
	UserID      string `json:"user_id"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Role        string `json:"role"`
	Type        string `json:"type"` // "admin" or "customer"
	AuthVersion int64  `json:"auth_version"`
}

type Principal struct {
	UserID      string
	Email       string
	Phone       string
	Role        string
	Type        string // "admin" or "customer"
	AuthVersion int64
}

type UserCredentials struct {
	ID              string
	Name            string
	Email           string
	PasswordHash    string
	Role            string
	Status          string
	LastLoginAt     *time.Time
	CanAuthenticate bool
	AuthVersion     int64
}

func (u *UserCredentials) Principal() Principal {
	return Principal{
		UserID:      u.ID,
		Email:       u.Email,
		Role:        u.Role,
		Type:        PrincipalTypeAdmin,
		AuthVersion: u.AuthVersion,
	}
}

func ToUserResponse(user *UserCredentials) UserResponse {
	return UserResponse{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
	}
}
