package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadFromEnvAppliesDefaults(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")

	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("loadFromEnv() error = %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Fatalf("expected default server port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Auth.JWTSecret != "test-secret" {
		t.Fatalf("expected JWT secret from env")
	}
	if cfg.Auth.JWTTTL != 24*time.Hour {
		t.Fatalf("expected default JWT TTL 24h, got %s", cfg.Auth.JWTTTL)
	}
	if cfg.Database.Host != "localhost" {
		t.Fatalf("expected default database host localhost, got %s", cfg.Database.Host)
	}
	if cfg.Database.Port != 5432 {
		t.Fatalf("expected default database port 5432, got %d", cfg.Database.Port)
	}
	if cfg.Database.Name != "trendmerch" {
		t.Fatalf("expected default database name trendmerch, got %s", cfg.Database.Name)
	}
	if cfg.Database.Username != "trendmerch" {
		t.Fatalf("expected default database username trendmerch, got %s", cfg.Database.Username)
	}
	if cfg.Database.Password != "password1234" {
		t.Fatalf("expected default database password password1234, got %s", cfg.Database.Password)
	}
	if cfg.Database.Schema != "public" {
		t.Fatalf("expected default database schema public, got %s", cfg.Database.Schema)
	}
	if cfg.Database.SSLMode != "disable" {
		t.Fatalf("expected default database sslmode disable, got %s", cfg.Database.SSLMode)
	}
	if cfg.Database.MaxOpenConns != 25 {
		t.Fatalf("expected default max open conns 25, got %d", cfg.Database.MaxOpenConns)
	}
	if cfg.Database.MaxIdleConns != 10 {
		t.Fatalf("expected default max idle conns 10, got %d", cfg.Database.MaxIdleConns)
	}
	if cfg.Database.ConnMaxLifetime != time.Hour {
		t.Fatalf("expected default conn max lifetime 1h, got %s", cfg.Database.ConnMaxLifetime)
	}
	if cfg.Database.ConnMaxIdleTime != 30*time.Minute {
		t.Fatalf("expected default conn max idle time 30m, got %s", cfg.Database.ConnMaxIdleTime)
	}
	if cfg.Sentry.DSN != "" {
		t.Fatalf("expected Sentry to be disabled by default, got DSN %q", cfg.Sentry.DSN)
	}
	if cfg.Sentry.Environment != "local" {
		t.Fatalf("expected default Sentry environment local, got %q", cfg.Sentry.Environment)
	}
	if !cfg.Sentry.EnableTracing || cfg.Sentry.TracesSampleRate != 0.1 {
		t.Fatalf("unexpected default Sentry tracing config: %#v", cfg.Sentry)
	}
	if !cfg.Sentry.EnableLogs || !cfg.Sentry.EnableMetrics {
		t.Fatalf("expected Sentry logs and metrics enabled by default: %#v", cfg.Sentry)
	}
	if !cfg.SMSOTPEnabled {
		t.Fatal("expected local phone OTP capability enabled by default")
	}
}

func TestLoadFromEnvLoadsSentryConfig(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("SENTRY_DSN", "https://public@example.invalid/1")
	t.Setenv("SENTRY_ENVIRONMENT", "staging")
	t.Setenv("SENTRY_RELEASE", "trendmerch-api@abc123")
	t.Setenv("SENTRY_ENABLE_TRACING", "true")
	t.Setenv("SENTRY_TRACES_SAMPLE_RATE", "0.25")
	t.Setenv("SENTRY_ENABLE_LOGS", "false")
	t.Setenv("SENTRY_ENABLE_METRICS", "false")

	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("loadFromEnv() error = %v", err)
	}

	if cfg.Sentry.DSN != "https://public@example.invalid/1" {
		t.Fatalf("unexpected Sentry DSN %q", cfg.Sentry.DSN)
	}
	if cfg.Sentry.Environment != "staging" {
		t.Fatalf("unexpected Sentry environment %q", cfg.Sentry.Environment)
	}
	if cfg.Sentry.Release != "trendmerch-api@abc123" {
		t.Fatalf("unexpected Sentry release %q", cfg.Sentry.Release)
	}
	if !cfg.Sentry.EnableTracing || cfg.Sentry.TracesSampleRate != 0.25 {
		t.Fatalf("unexpected Sentry tracing config: %#v", cfg.Sentry)
	}
	if cfg.Sentry.EnableLogs || cfg.Sentry.EnableMetrics {
		t.Fatalf("unexpected Sentry logs/metrics config: %#v", cfg.Sentry)
	}
}

func TestLoadFromEnvRequiresJWTSecret(t *testing.T) {
	clearConfigEnv(t)

	_, err := loadFromEnv()
	if err == nil {
		t.Fatal("expected missing JWT_SECRET to return an error")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected error to mention JWT_SECRET, got %v", err)
	}
}

func TestProductionRequiresCustomerEmailAuthSecrets(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("APP_ENV", "production")
	if _, err := loadFromEnv(); err == nil || !strings.Contains(err.Error(), "customer email auth") {
		t.Fatalf("expected production SMTP/pepper error, got %v", err)
	}
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_USERNAME", "user")
	t.Setenv("SMTP_PASSWORD", "secret")
	t.Setenv("SMTP_FROM_ADDRESS", "auth@example.com")
	t.Setenv("SMTP_TLS_MODE", "starttls")
	t.Setenv("OTP_PEPPER", "independent-secret")
	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("expected complete production email config, got %v", err)
	}
	if cfg.SMSOTPEnabled {
		t.Fatal("expected production phone OTP disabled by default")
	}
}

func TestProductionRejectsUnencryptedAuthenticatedSMTP(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("APP_ENV", "production")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_USERNAME", "user")
	t.Setenv("SMTP_PASSWORD", "secret")
	t.Setenv("SMTP_FROM_ADDRESS", "auth@example.com")
	t.Setenv("OTP_PEPPER", "independent-secret")
	t.Setenv("SMTP_TLS_MODE", "none")

	if _, err := loadFromEnv(); err == nil || !strings.Contains(err.Error(), "SMTP_TLS_MODE") {
		t.Fatalf("expected production SMTP TLS error, got %v", err)
	}
}

func TestProductionRejectsConsolePhoneOTP(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("APP_ENV", "production")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_USERNAME", "user")
	t.Setenv("SMTP_PASSWORD", "secret")
	t.Setenv("SMTP_FROM_ADDRESS", "auth@example.com")
	t.Setenv("SMTP_TLS_MODE", "starttls")
	t.Setenv("OTP_PEPPER", "independent-secret")
	t.Setenv("SMS_OTP_ENABLED", "true")

	if _, err := loadFromEnv(); err == nil || !strings.Contains(err.Error(), "real SMS sender") {
		t.Fatalf("expected production SMS sender error, got %v", err)
	}
}

func TestSMSOTPEnabledCanBeConfigured(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("SMS_OTP_ENABLED", "false")
	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("loadFromEnv() error = %v", err)
	}
	if cfg.SMSOTPEnabled {
		t.Fatal("expected explicitly disabled phone OTP capability")
	}
}

func TestLoadFromEnvRejectsInvalidExplicitValues(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{name: "server port", key: "PORT", val: "not-a-port"},
		{name: "database port", key: "TRENDMERCH_DB_PORT", val: "not-a-port"},
		{name: "max open conns", key: "DB_MAX_OPEN_CONNS", val: "not-a-number"},
		{name: "jwt ttl", key: "JWT_TTL", val: "tomorrow"},
		{name: "conn max lifetime", key: "DB_CONN_MAX_LIFETIME", val: "later"},
		{name: "conn max idle time", key: "DB_CONN_MAX_IDLE_TIME", val: "soon"},
		{name: "Sentry tracing enabled", key: "SENTRY_ENABLE_TRACING", val: "sometimes"},
		{name: "Sentry traces sample rate", key: "SENTRY_TRACES_SAMPLE_RATE", val: "many"},
		{name: "Sentry logs enabled", key: "SENTRY_ENABLE_LOGS", val: "sometimes"},
		{name: "Sentry metrics enabled", key: "SENTRY_ENABLE_METRICS", val: "sometimes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("JWT_SECRET", "test-secret")
			t.Setenv(tt.key, tt.val)

			_, err := loadFromEnv()
			if err == nil {
				t.Fatalf("expected invalid %s to return an error", tt.key)
			}
			if !strings.Contains(err.Error(), tt.key) {
				t.Fatalf("expected error to mention %s, got %v", tt.key, err)
			}
		})
	}
}

func TestLoadFromEnvRejectsOutOfRangeSentryTraceSampleRate(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("SENTRY_TRACES_SAMPLE_RATE", "1.1")

	_, err := loadFromEnv()
	if err == nil || !strings.Contains(err.Error(), "SENTRY_TRACES_SAMPLE_RATE") {
		t.Fatalf("expected invalid Sentry trace sample rate error, got %v", err)
	}
}

func TestLoadFromEnvPreservesDatabaseURLOverride(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("DATABASE_URL", "postgres://user:pass@example.com:5432/trendmerch?sslmode=require")

	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("loadFromEnv() error = %v", err)
	}

	if cfg.Database.URL != "postgres://user:pass@example.com:5432/trendmerch?sslmode=require" {
		t.Fatalf("expected database URL override to be preserved, got %s", cfg.Database.URL)
	}
}

func TestLoadIgnoresMissingDotenvFile(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("PORT", "9090")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Port != 9090 {
		t.Fatalf("expected configured server port 9090, got %d", cfg.Server.Port)
	}
}

func TestPathaoCanUseBookingSelectedStoreWithoutWebhookConfiguration(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("PATHAO_ENABLED", "true")
	t.Setenv("PATHAO_CLIENT_ID", "client")
	t.Setenv("PATHAO_CLIENT_SECRET", "secret")
	t.Setenv("PATHAO_USERNAME", "merchant@example.com")
	t.Setenv("PATHAO_PASSWORD", "password")

	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("loadFromEnv() error = %v", err)
	}
	if !cfg.Pathao.Enabled || cfg.Pathao.DefaultStoreID != 0 {
		t.Fatalf("unexpected Pathao config: %#v", cfg.Pathao)
	}
}

func TestProductionPathaoRequiresWebhookAndTokenEncryption(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("PATHAO_ENABLED", "true")
	t.Setenv("PATHAO_BASE_URL", "https://api-hermes.pathao.com")
	t.Setenv("PATHAO_CLIENT_ID", "client")
	t.Setenv("PATHAO_CLIENT_SECRET", "secret")
	t.Setenv("PATHAO_USERNAME", "merchant@example.com")
	t.Setenv("PATHAO_PASSWORD", "password")

	if _, err := loadFromEnv(); err == nil {
		t.Fatal("expected production security configuration error")
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	for _, key := range []string{
		"PORT",
		"APP_ENV",
		"JWT_SECRET",
		"JWT_TTL",
		"OTP_PEPPER",
		"SMS_OTP_ENABLED",
		"SMTP_HOST",
		"SMTP_PORT",
		"SMTP_USERNAME",
		"SMTP_PASSWORD",
		"SMTP_FROM_ADDRESS",
		"SMTP_FROM_NAME",
		"SMTP_TLS_MODE",
		"SMTP_TIMEOUT",
		"DATABASE_URL",
		"TRENDMERCH_DB_HOST",
		"TRENDMERCH_DB_PORT",
		"TRENDMERCH_DB_DATABASE",
		"TRENDMERCH_DB_USERNAME",
		"TRENDMERCH_DB_PASSWORD",
		"TRENDMERCH_DB_SCHEMA",
		"TRENDMERCH_DB_SSLMODE",
		"DB_MAX_OPEN_CONNS",
		"DB_MAX_IDLE_CONNS",
		"DB_CONN_MAX_LIFETIME",
		"DB_CONN_MAX_IDLE_TIME",
		"PATHAO_ENABLED",
		"PATHAO_BASE_URL",
		"PATHAO_CLIENT_ID",
		"PATHAO_CLIENT_SECRET",
		"PATHAO_USERNAME",
		"PATHAO_PASSWORD",
		"PATHAO_DEFAULT_STORE_ID",
		"PATHAO_WEBHOOK_SECRET",
		"PATHAO_WEBHOOK_INTEGRATION_HEADER",
		"PATHAO_TOKEN_ENCRYPTION_KEY",
		"SENTRY_DSN",
		"SENTRY_ENVIRONMENT",
		"SENTRY_RELEASE",
		"SENTRY_ENABLE_TRACING",
		"SENTRY_TRACES_SAMPLE_RATE",
		"SENTRY_ENABLE_LOGS",
		"SENTRY_ENABLE_METRICS",
	} {
		t.Setenv(key, "")
	}
}
