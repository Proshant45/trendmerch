package courier

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"gorm.io/gorm"
	"io"
	"strings"
	"time"
)

type StoredToken struct {
	AccessToken, RefreshToken string
	ExpiresAt                 time.Time
}
type TokenStore interface {
	Load(context.Context, string) (StoredToken, error)
	Save(context.Context, string, StoredToken) error
}
type encryptedTokenRow struct {
	Provider                                    string `gorm:"primaryKey"`
	EncryptedAccessToken, EncryptedRefreshToken []byte
	ExpiresAt, UpdatedAt                        time.Time
}

func (encryptedTokenRow) TableName() string { return "courier_tokens" }

type SQLTokenStore struct {
	db   *gorm.DB
	aead cipher.AEAD
}

func NewSQLTokenStore(db *gorm.DB, key string) (TokenStore, error) {
	if strings.TrimSpace(key) == "" {
		return nil, nil
	}
	sum := sha256.Sum256([]byte(key))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &SQLTokenStore{db: db, aead: aead}, nil
}
func (s *SQLTokenStore) seal(v string) ([]byte, error) {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return s.aead.Seal(nonce, nonce, []byte(v), nil), nil
}
func (s *SQLTokenStore) open(v []byte) (string, error) {
	n := s.aead.NonceSize()
	if len(v) < n {
		return "", errors.New("invalid encrypted courier token")
	}
	plain, err := s.aead.Open(nil, v[:n], v[n:], nil)
	return string(plain), err
}
func (s *SQLTokenStore) Load(ctx context.Context, provider string) (StoredToken, error) {
	var row encryptedTokenRow
	if err := s.db.WithContext(ctx).First(&row, "provider = ?", provider).Error; err != nil {
		return StoredToken{}, err
	}
	access, err := s.open(row.EncryptedAccessToken)
	if err != nil {
		return StoredToken{}, err
	}
	refresh := ""
	if len(row.EncryptedRefreshToken) > 0 {
		refresh, err = s.open(row.EncryptedRefreshToken)
	}
	return StoredToken{AccessToken: access, RefreshToken: refresh, ExpiresAt: row.ExpiresAt}, err
}
func (s *SQLTokenStore) Save(ctx context.Context, provider string, t StoredToken) error {
	access, err := s.seal(t.AccessToken)
	if err != nil {
		return err
	}
	var refresh []byte
	if t.RefreshToken != "" {
		refresh, err = s.seal(t.RefreshToken)
		if err != nil {
			return err
		}
	}
	row := encryptedTokenRow{Provider: provider, EncryptedAccessToken: access, EncryptedRefreshToken: refresh, ExpiresAt: t.ExpiresAt, UpdatedAt: time.Now().UTC()}
	return s.db.WithContext(ctx).Save(&row).Error
}
