package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

type jwtClaims struct {
	UserID      string `json:"user_id"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	Role        string `json:"role,omitempty"`
	Type        string `json:"type"`
	AuthVersion int64  `json:"auth_version,omitempty"`
	jwt.RegisteredClaims
}

func NewJWTManager(secret string, ttl time.Duration) (*JWTManager, error) {
	if secret == "" {
		return nil, ErrJWTSecretRequired
	}
	return &JWTManager{secret: []byte(secret), ttl: ttl}, nil
}

func (m *JWTManager) Generate(principal Principal) (string, error) {
	return m.GenerateFor(principal, m.ttl)
}

func (m *JWTManager) GenerateFor(principal Principal, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := jwtClaims{
		UserID:      principal.UserID,
		Email:       principal.Email,
		Phone:       principal.Phone,
		Role:        principal.Role,
		Type:        principal.Type,
		AuthVersion: principal.AuthVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   principal.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *JWTManager) ExpiresAt(ttl time.Duration) time.Time { return time.Now().Add(ttl) }

func (m *JWTManager) Parse(tokenString string) (Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwtClaims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil {
		return Claims{}, ErrUnauthorized
	}

	claims, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return Claims{}, ErrUnauthorized
	}

	return Claims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Phone:       claims.Phone,
		Role:        claims.Role,
		Type:        claims.Type,
		AuthVersion: claims.AuthVersion,
	}, nil
}
