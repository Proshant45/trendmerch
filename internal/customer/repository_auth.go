package customer

import (
	"context"
	"crypto/hmac"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"trendmerch-api/internal/auth"
)

type AuthRepository interface {
	FindByEmail(ctx context.Context, email string) (*Customer, error)
	SavePendingRegistration(ctx context.Context, registration *CustomerRegistration) error
	CreateChallenge(ctx context.Context, challenge *AuthChallenge) error
	GetChallenge(ctx context.Context, id, purpose string) (*AuthChallenge, error)
	GetLatestChallenge(ctx context.Context, destination, purpose string) (*AuthChallenge, error)
	FindRegistration(ctx context.Context, id string) (*CustomerRegistration, error)
	CountChallenges(ctx context.Context, destination, requestIP string, since time.Time) (destinationCount, ipCount int64, err error)
	InvalidateChallenge(ctx context.Context, id string, at time.Time) error
	ActivateRegistration(ctx context.Context, challengeID string, digest []byte, now time.Time) (*Customer, error)
	AuthenticatePhone(ctx context.Context, challengeID string, digest []byte, now time.Time) (*Customer, error)
	CreateResetSession(ctx context.Context, challengeID string, digest, tokenDigest []byte, expiresAt, now time.Time) error
	CompletePasswordReset(ctx context.Context, tokenDigest []byte, passwordHash string, now time.Time) (*Customer, error)
	MarkCustomerLogin(ctx context.Context, customerID string, at time.Time) error
}

func (r *SQLRepository) FindCustomerPrincipal(ctx context.Context, customerID string) (auth.Principal, bool, error) {
	c, err := r.FindByID(ctx, customerID)
	if err != nil {
		return auth.Principal{}, false, err
	}
	email := ""
	if c.EmailNormalized != nil {
		email = *c.EmailNormalized
	}
	return auth.Principal{UserID: c.ID, Email: email, Phone: c.PhoneNormalized, Type: auth.PrincipalTypeCustomer, AuthVersion: c.AuthVersion}, c.AuthStatus == "active", nil
}

func (r *SQLRepository) FindByEmail(ctx context.Context, email string) (*Customer, error) {
	var c Customer
	err := r.db.WithContext(ctx).Where("email_normalized = ?", email).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCustomerNotFound
	}
	return &c, err
}

func (r *SQLRepository) SavePendingRegistration(ctx context.Context, registration *CustomerRegistration) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&Customer{}).Where("email_normalized = ?", registration.EmailNormalized).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrDuplicateEmail
		}
		if err := tx.Model(&Customer{}).Where("phone_normalized = ?", registration.PhoneNormalized).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrDuplicatePhone
		}
		var existing CustomerRegistration
		err := tx.Where("completed_at IS NULL AND (email_normalized = ? OR phone_normalized = ?)", registration.EmailNormalized, registration.PhoneNormalized).Order("created_at DESC").First(&existing).Error
		if err == nil {
			registration.ID = existing.ID
			registration.CreatedAt = existing.CreatedAt
			return tx.Model(&existing).Updates(map[string]any{"name": registration.Name, "email": registration.Email, "email_normalized": registration.EmailNormalized, "phone_raw": registration.PhoneRaw, "phone_normalized": registration.PhoneNormalized, "password_hash": registration.PasswordHash, "expires_at": registration.ExpiresAt, "updated_at": registration.UpdatedAt}).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return tx.Create(registration).Error
	})
}

func (r *SQLRepository) CreateChallenge(ctx context.Context, challenge *AuthChallenge) error {
	return r.db.WithContext(ctx).Create(challenge).Error
}

func (r *SQLRepository) GetChallenge(ctx context.Context, id, purpose string) (*AuthChallenge, error) {
	var c AuthChallenge
	err := r.db.WithContext(ctx).Where("id = ? AND purpose = ?", id, purpose).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrChallengeNotFound
	}
	return &c, err
}

func (r *SQLRepository) GetLatestChallenge(ctx context.Context, destination, purpose string) (*AuthChallenge, error) {
	var c AuthChallenge
	err := r.db.WithContext(ctx).Where("destination_normalized = ? AND purpose = ? AND consumed_at IS NULL AND invalidated_at IS NULL", destination, purpose).Order("created_at DESC").First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrChallengeNotFound
	}
	return &c, err
}

func (r *SQLRepository) FindRegistration(ctx context.Context, id string) (*CustomerRegistration, error) {
	var registration CustomerRegistration
	err := r.db.WithContext(ctx).First(&registration, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrChallengeNotFound
	}
	return &registration, err
}

func (r *SQLRepository) CountChallenges(ctx context.Context, destination, requestIP string, since time.Time) (int64, int64, error) {
	var destinationCount, ipCount int64
	if err := r.db.WithContext(ctx).Model(&AuthChallenge{}).Where("destination_normalized = ? AND created_at >= ?", destination, since).Count(&destinationCount).Error; err != nil {
		return 0, 0, err
	}
	if requestIP != "" {
		if err := r.db.WithContext(ctx).Model(&AuthChallenge{}).Where("request_ip = ? AND created_at >= ?", requestIP, since).Count(&ipCount).Error; err != nil {
			return 0, 0, err
		}
	}
	return destinationCount, ipCount, nil
}

func (r *SQLRepository) InvalidateChallenge(ctx context.Context, id string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&AuthChallenge{}).Where("id = ? AND consumed_at IS NULL").Update("invalidated_at", at).Error
}

func verifyLockedChallenge(tx *gorm.DB, id, purpose string, digest []byte, now time.Time) (*AuthChallenge, error) {
	var challenge AuthChallenge
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND purpose = ?", id, purpose).First(&challenge).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrChallengeNotFound
	}
	if err != nil {
		return nil, err
	}
	if challenge.ConsumedAt != nil || challenge.InvalidatedAt != nil || !now.Before(challenge.ExpiresAt) {
		return nil, ErrChallengeNotFound
	}
	if challenge.Attempts >= challenge.MaxAttempts {
		return nil, ErrOTPMaxAttempts
	}
	challenge.Attempts++
	if err := tx.Model(&challenge).Update("attempts", challenge.Attempts).Error; err != nil {
		return nil, err
	}
	if !hmac.Equal(challenge.CodeDigest, digest) {
		return nil, ErrOTPInvalid
	}
	if err := tx.Model(&challenge).Update("consumed_at", now).Error; err != nil {
		return nil, err
	}
	challenge.ConsumedAt = &now
	return &challenge, nil
}

func (r *SQLRepository) ActivateRegistration(ctx context.Context, challengeID string, digest []byte, now time.Time) (*Customer, error) {
	var customer Customer
	var verificationErr error
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		challenge, err := verifyLockedChallenge(tx, challengeID, "registration", digest, now)
		if err != nil {
			if errors.Is(err, ErrOTPInvalid) {
				verificationErr = err
				return nil
			}
			return err
		}
		if challenge.RegistrationID == nil {
			return ErrChallengeNotFound
		}
		var registration CustomerRegistration
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&registration, "id = ?", *challenge.RegistrationID).Error; err != nil {
			return ErrChallengeNotFound
		}
		if registration.CompletedAt != nil || !now.Before(registration.ExpiresAt) {
			return ErrChallengeNotFound
		}
		var count int64
		if err := tx.Model(&Customer{}).Where("email_normalized = ?", registration.EmailNormalized).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrDuplicateEmail
		}
		if err := tx.Model(&Customer{}).Where("phone_normalized = ?", registration.PhoneNormalized).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrDuplicatePhone
		}
		customer = Customer{Name: registration.Name, PhoneRaw: registration.PhoneRaw, PhoneNormalized: registration.PhoneNormalized, Email: registration.Email, EmailNormalized: &registration.EmailNormalized, PasswordHash: &registration.PasswordHash, EmailVerifiedAt: &now, LastLoginAt: &now, AuthStatus: "active", AuthVersion: 1, CreatedAt: now, UpdatedAt: now}
		if err := tx.Create(&customer).Error; err != nil {
			return err
		}
		return tx.Model(&registration).Updates(map[string]any{"completed_at": now, "updated_at": now}).Error
	})
	if err == nil && verificationErr != nil {
		err = verificationErr
	}
	return &customer, err
}

func (r *SQLRepository) AuthenticatePhone(ctx context.Context, challengeID string, digest []byte, now time.Time) (*Customer, error) {
	var customer Customer
	var verificationErr error
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		challenge, err := verifyLockedChallenge(tx, challengeID, "phone_login", digest, now)
		if err != nil {
			if errors.Is(err, ErrOTPInvalid) {
				verificationErr = err
				return nil
			}
			return err
		}
		if challenge.Decoy || challenge.CustomerID == nil {
			verificationErr = ErrOTPInvalid
			return nil
		}
		if err := tx.First(&customer, "id = ?", *challenge.CustomerID).Error; err != nil {
			return ErrOTPInvalid
		}
		if customer.AuthStatus != "active" {
			return ErrOTPInvalid
		}
		return tx.Model(&customer).Update("last_login_at", now).Error
	})
	if err == nil && verificationErr != nil {
		err = verificationErr
	}
	return &customer, err
}

func (r *SQLRepository) CreateResetSession(ctx context.Context, challengeID string, digest, tokenDigest []byte, expiresAt, now time.Time) error {
	var verificationErr error
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		challenge, err := verifyLockedChallenge(tx, challengeID, "password_reset", digest, now)
		if err != nil {
			if errors.Is(err, ErrOTPInvalid) {
				verificationErr = err
				return nil
			}
			return err
		}
		if challenge.Decoy || challenge.CustomerID == nil {
			verificationErr = ErrOTPInvalid
			return nil
		}
		return tx.Create(&PasswordResetSession{CustomerID: *challenge.CustomerID, TokenDigest: tokenDigest, ExpiresAt: expiresAt, CreatedAt: now}).Error
	})
	if err == nil && verificationErr != nil {
		return verificationErr
	}
	return err
}

func (r *SQLRepository) CompletePasswordReset(ctx context.Context, tokenDigest []byte, passwordHash string, now time.Time) (*Customer, error) {
	var customer Customer
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var session PasswordResetSession
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_digest = ?", tokenDigest).First(&session).Error
		if err != nil || session.ConsumedAt != nil || !now.Before(session.ExpiresAt) {
			return ErrResetTokenInvalid
		}
		if err := tx.First(&customer, "id = ?", session.CustomerID).Error; err != nil {
			return ErrResetTokenInvalid
		}
		if customer.AuthStatus != "active" {
			return ErrResetTokenInvalid
		}
		if err := tx.Model(&customer).Updates(map[string]any{"password_hash": passwordHash, "auth_version": gorm.Expr("auth_version + 1"), "last_login_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		customer.PasswordHash = &passwordHash
		customer.AuthVersion++
		customer.LastLoginAt = &now
		if err := tx.Model(&session).Update("consumed_at", now).Error; err != nil {
			return err
		}
		return tx.Model(&AuthChallenge{}).Where("customer_id = ? AND consumed_at IS NULL", customer.ID).Update("invalidated_at", now).Error
	})
	return &customer, err
}

func (r *SQLRepository) MarkCustomerLogin(ctx context.Context, customerID string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&Customer{}).Where("id = ?", customerID).Update("last_login_at", at).Error
}
