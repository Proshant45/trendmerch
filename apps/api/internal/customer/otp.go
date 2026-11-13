package customer

import (
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
)

// OTPSender is the interface for delivering OTP codes to customers.
// Implementations include ConsoleSender (dev) and future SMS providers.
type OTPSender interface {
	Send(phone string, otp string) error
}

// ConsoleSender logs OTP codes to stdout for development use.
type ConsoleSender struct{}

func NewConsoleSender() *ConsoleSender {
	return &ConsoleSender{}
}

func (s *ConsoleSender) Send(phone string, otp string) error {
	slog.Info("OTP code generated",
		"phone", phone,
		"otp", otp,
		"note", "DEV MODE — replace with SMS provider in production",
	)
	return nil
}

// GenerateOTP returns a cryptographically random 6-digit OTP code.
func GenerateOTP() (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(OTPLength)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("generate otp: %w", err)
	}
	return fmt.Sprintf("%0*d", OTPLength, n), nil
}
