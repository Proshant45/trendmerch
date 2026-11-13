package customer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	postgresgorm "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"trendmerch-api/internal/auth"
)

type integrationEmailSender struct {
	mu                  sync.Mutex
	registration, reset map[string]string
}

func newIntegrationEmailSender() *integrationEmailSender {
	return &integrationEmailSender{registration: map[string]string{}, reset: map[string]string{}}
}
func (s *integrationEmailSender) SendRegistrationOTP(_ context.Context, email, _ string, otp string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.registration[email] = otp
	return nil
}
func (s *integrationEmailSender) SendPasswordResetOTP(_ context.Context, email, _ string, otp string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reset[email] = otp
	return nil
}
func (s *integrationEmailSender) code(values map[string]string, destination string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return values[destination]
}

func TestCustomerRegistrationLoginPhoneAndResetJourney(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startCustomerAuthDatabase(t)
	repo := NewRepository(db)
	jwt, err := auth.NewJWTManager("customer-auth-integration-secret", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	emailSender := newIntegrationEmailSender()
	smsSender := newFakeOTPSender()
	svc := NewService(repo, smsSender, jwt, WithEmailAuth(emailSender, "integration-otp-pepper"))
	ctx := t.Context()

	challenge, err := svc.Register(ctx, RegisterRequest{Name: "Customer One", Email: " Customer@Example.COM ", Phone: "01712345678", Password: " untrimmed-password ", RequestIP: "127.0.0.1"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	code := emailSender.code(emailSender.registration, "customer@example.com")
	if code == "" {
		t.Fatal("registration email was not sent")
	}
	if _, err := svc.VerifyRegistration(ctx, ChallengeRequest{ChallengeID: challenge.ChallengeID, OTP: "000000"}); !errors.Is(err, ErrOTPInvalid) {
		t.Fatalf("expected invalid OTP, got %v", err)
	}
	var attempts int
	if err := db.Table("customer_auth_challenges").Select("attempts").Where("id = ?", challenge.ChallengeID).Scan(&attempts).Error; err != nil || attempts != 1 {
		t.Fatalf("failed attempt did not persist: attempts=%d err=%v", attempts, err)
	}

	type result struct {
		response *CustomerAuthResponse
		err      error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for range 2 {
		go func() {
			<-start
			response, err := svc.VerifyRegistration(ctx, ChallengeRequest{ChallengeID: challenge.ChallengeID, OTP: code})
			results <- result{response, err}
		}()
	}
	close(start)
	var registered *CustomerAuthResponse
	successes := 0
	for range 2 {
		r := <-results
		if r.err == nil {
			successes++
			registered = r.response
		}
	}
	if successes != 1 || registered == nil {
		t.Fatalf("expected one atomic registration success, got %d", successes)
	}
	if registered.ExpiresAt.Sub(time.Now()) < 23*time.Hour {
		t.Fatalf("unexpected normal session expiry: %s", registered.ExpiresAt)
	}

	login, err := svc.Login(ctx, CustomerLoginRequest{Email: "CUSTOMER@example.com", Password: " untrimmed-password ", RememberMe: true})
	if err != nil {
		t.Fatalf("email login: %v", err)
	}
	if login.ExpiresAt.Sub(time.Now()) < 29*24*time.Hour {
		t.Fatalf("remember-me session too short: %s", login.ExpiresAt)
	}
	if _, err := svc.Login(ctx, CustomerLoginRequest{Email: "missing@example.com", Password: "wrong"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("unknown login must be generic: %v", err)
	}

	if err := svc.RequestOTP(ctx, RequestOTPRequest{Phone: "01912345678", RequestIP: "127.0.0.2"}); err != nil {
		t.Fatalf("unknown phone request must be generic: %v", err)
	}
	var count int64
	if err := db.Model(&Customer{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("unknown phone created a customer: count=%d err=%v", count, err)
	}
	if err := svc.RequestOTP(ctx, RequestOTPRequest{Phone: "01712345678", RequestIP: "127.0.0.3"}); err != nil {
		t.Fatalf("known phone request: %v", err)
	}
	phoneCode := smsSender.sent["+8801712345678"]
	if _, err := svc.VerifyOTP(ctx, VerifyOTPRequest{Phone: "01712345678", OTP: phoneCode}); err != nil {
		t.Fatalf("known phone verification: %v", err)
	}

	resetChallenge, err := svc.RequestPasswordReset(ctx, PasswordResetRequest{Email: "customer@example.com", RequestIP: "127.0.0.4"})
	if err != nil {
		t.Fatalf("reset request: %v", err)
	}
	resetCode := emailSender.code(emailSender.reset, "customer@example.com")
	reset, err := svc.VerifyPasswordReset(ctx, ChallengeRequest{ChallengeID: resetChallenge.ChallengeID, OTP: resetCode})
	if err != nil {
		t.Fatalf("reset verify: %v", err)
	}
	oldClaims, err := jwt.Parse(login.Token)
	if err != nil {
		t.Fatal(err)
	}
	completed, err := svc.CompletePasswordReset(ctx, PasswordResetCompleteRequest{ResetToken: reset.ResetToken, Password: "new-password-123"})
	if err != nil {
		t.Fatalf("reset complete: %v", err)
	}
	if _, err := svc.CompletePasswordReset(ctx, PasswordResetCompleteRequest{ResetToken: reset.ResetToken, Password: "another-password"}); !errors.Is(err, ErrResetTokenInvalid) {
		t.Fatalf("reset token was reusable: %v", err)
	}
	newClaims, err := jwt.Parse(completed.Token)
	if err != nil {
		t.Fatal(err)
	}
	if newClaims.AuthVersion != oldClaims.AuthVersion+1 {
		t.Fatalf("password reset did not invalidate old JWT version: old=%d new=%d", oldClaims.AuthVersion, newClaims.AuthVersion)
	}
	contents, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", "0007_add_customer_account_auth.sql"))
	if err != nil {
		t.Fatal(err)
	}
	downParts := strings.SplitN(string(contents), "-- +goose Down", 2)
	if len(downParts) != 2 {
		t.Fatal("migration 0007 has no Down section")
	}
	if err := db.Exec(downParts[1]).Error; err != nil {
		t.Fatalf("migration 0007 down: %v", err)
	}
	if db.Migrator().HasColumn("customers", "email_normalized") {
		t.Fatal("migration down left customer auth columns")
	}
	if !db.Migrator().HasTable("customer_otps") {
		t.Fatal("migration down did not restore legacy OTP table")
	}
}

func startCustomerAuthDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:16-alpine", postgres.WithDatabase("trendmerch_auth"), postgres.WithUsername("trendmerch"), postgres.WithPassword("test-password"), testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second)))
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("terminate postgres: %v", err)
		}
	})
	connectionString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgresgorm.Open(connectionString), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.TrimPrefix(strings.SplitN(string(contents), "-- +goose Down", 2)[0], "-- +goose Up")
		if err := db.Exec(up).Error; err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(path), err)
		}
	}
	return db
}
