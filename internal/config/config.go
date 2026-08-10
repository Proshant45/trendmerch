package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server        ServerConfig
	Auth          AuthConfig
	Database      DatabaseConfig
	Storage       StorageConfig
	Pathao        PathaoConfig
	Sentry        SentryConfig
	Email         EmailConfig
	SMSOTPEnabled bool
}

type EmailConfig struct {
	Host, Username, Password, FromAddress, FromName, TLSMode, OTPPepper string
	Port                                                                int
	Timeout                                                             time.Duration
}

type SentryConfig struct {
	DSN              string
	Environment      string
	Release          string
	EnableTracing    bool
	TracesSampleRate float64
	EnableLogs       bool
	EnableMetrics    bool
}

type PathaoConfig struct {
	Enabled                                                     bool
	BaseURL, ClientID, ClientSecret, Username, Password         string
	DefaultStoreID                                              int64
	WebhookSecret, WebhookIntegrationHeader, TokenEncryptionKey string
}

type ServerConfig struct {
	Port               int
	CORSAllowedOrigins []string
}

type AuthConfig struct {
	JWTSecret string
	JWTTTL    time.Duration
}

type DatabaseConfig struct {
	Host            string
	Port            int
	Name            string
	Username        string
	Password        string
	Schema          string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	URL             string
}

type StorageConfig struct {
	R2AccountID       string
	R2EndpointURL     string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2Bucket          string
	R2PublicBaseURL   string
	R2Region          string
	R2PresignTTL      time.Duration
}

func (c StorageConfig) Configured() bool {
	return strings.TrimSpace(c.R2EndpointURL) != "" &&
		strings.TrimSpace(c.R2AccessKeyID) != "" &&
		strings.TrimSpace(c.R2SecretAccessKey) != "" &&
		strings.TrimSpace(c.R2Bucket) != "" &&
		strings.TrimSpace(c.R2PublicBaseURL) != ""
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}
	return loadFromEnv()
}

func loadFromEnv() (Config, error) {
	server, err := loadServerConfig()
	if err != nil {
		return Config{}, err
	}

	auth, err := loadAuthConfig()
	if err != nil {
		return Config{}, err
	}

	database, err := loadDatabaseConfig()
	if err != nil {
		return Config{}, err
	}

	storage, err := loadStorageConfig()
	if err != nil {
		return Config{}, err
	}
	pathao, err := loadPathaoConfig()
	if err != nil {
		return Config{}, err
	}

	sentryConfig, err := loadSentryConfig()
	if err != nil {
		return Config{}, err
	}
	email, err := loadEmailConfig()
	if err != nil {
		return Config{}, err
	}
	production := strings.EqualFold(getEnv("APP_ENV", "local"), "production")
	smsOTPEnabled, err := getEnvBool("SMS_OTP_ENABLED", !production)
	if err != nil {
		return Config{}, err
	}
	if production && smsOTPEnabled {
		return Config{}, errors.New("SMS_OTP_ENABLED cannot be enabled in production until a real SMS sender is configured")
	}

	return Config{
		Server:        server,
		Auth:          auth,
		Database:      database,
		Storage:       storage,
		Pathao:        pathao,
		Sentry:        sentryConfig,
		Email:         email,
		SMSOTPEnabled: smsOTPEnabled,
	}, nil
}

func loadEmailConfig() (EmailConfig, error) {
	port, err := getEnvInt("SMTP_PORT", 1025)
	if err != nil {
		return EmailConfig{}, err
	}
	timeout, err := getEnvDuration("SMTP_TIMEOUT", 10*time.Second)
	if err != nil {
		return EmailConfig{}, err
	}
	cfg := EmailConfig{Host: getEnv("SMTP_HOST", "localhost"), Port: port, Username: getEnv("SMTP_USERNAME", ""), Password: getEnv("SMTP_PASSWORD", ""), FromAddress: getEnv("SMTP_FROM_ADDRESS", "auth@trendmerch.local"), FromName: getEnv("SMTP_FROM_NAME", "TrendMerch"), TLSMode: strings.ToLower(getEnv("SMTP_TLS_MODE", "none")), Timeout: timeout, OTPPepper: getEnv("OTP_PEPPER", "")}
	if cfg.TLSMode != "none" && cfg.TLSMode != "starttls" && cfg.TLSMode != "implicit" {
		return EmailConfig{}, errors.New("SMTP_TLS_MODE must be none, starttls, or implicit")
	}
	if strings.EqualFold(getEnv("APP_ENV", "local"), "production") && (cfg.Host == "" || cfg.FromAddress == "" || cfg.OTPPepper == "" || cfg.Username == "" || cfg.Password == "") {
		return EmailConfig{}, errors.New("production customer email auth requires SMTP_HOST, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM_ADDRESS, and OTP_PEPPER")
	}
	if strings.EqualFold(getEnv("APP_ENV", "local"), "production") && cfg.TLSMode == "none" {
		return EmailConfig{}, errors.New("production customer email auth requires SMTP_TLS_MODE=starttls or implicit")
	}
	if cfg.OTPPepper == "" {
		cfg.OTPPepper = "local-development-only-change-me"
	}
	return cfg, nil
}

func loadSentryConfig() (SentryConfig, error) {
	enableTracing, err := getEnvBool("SENTRY_ENABLE_TRACING", true)
	if err != nil {
		return SentryConfig{}, err
	}
	tracesSampleRate, err := getEnvFloat64("SENTRY_TRACES_SAMPLE_RATE", 0.1)
	if err != nil {
		return SentryConfig{}, err
	}
	if tracesSampleRate < 0 || tracesSampleRate > 1 {
		return SentryConfig{}, errors.New("SENTRY_TRACES_SAMPLE_RATE must be between 0 and 1")
	}
	enableLogs, err := getEnvBool("SENTRY_ENABLE_LOGS", true)
	if err != nil {
		return SentryConfig{}, err
	}
	enableMetrics, err := getEnvBool("SENTRY_ENABLE_METRICS", true)
	if err != nil {
		return SentryConfig{}, err
	}

	return SentryConfig{
		DSN:              getEnv("SENTRY_DSN", ""),
		Environment:      getEnv("SENTRY_ENVIRONMENT", getEnv("APP_ENV", "local")),
		Release:          getEnv("SENTRY_RELEASE", ""),
		EnableTracing:    enableTracing,
		TracesSampleRate: tracesSampleRate,
		EnableLogs:       enableLogs,
		EnableMetrics:    enableMetrics,
	}, nil
}

func loadPathaoConfig() (PathaoConfig, error) {
	storeID, err := getEnvInt("PATHAO_DEFAULT_STORE_ID", 0)
	if err != nil {
		return PathaoConfig{}, err
	}
	enabled, err := strconv.ParseBool(getEnv("PATHAO_ENABLED", "false"))
	if err != nil {
		return PathaoConfig{}, fmt.Errorf("PATHAO_ENABLED: %w", err)
	}
	cfg := PathaoConfig{Enabled: enabled, BaseURL: strings.TrimRight(getEnv("PATHAO_BASE_URL", "https://courier-api-sandbox.pathao.com"), "/"), ClientID: getEnv("PATHAO_CLIENT_ID", ""), ClientSecret: getEnv("PATHAO_CLIENT_SECRET", ""), Username: getEnv("PATHAO_USERNAME", ""), Password: getEnv("PATHAO_PASSWORD", ""), DefaultStoreID: int64(storeID), WebhookSecret: getEnv("PATHAO_WEBHOOK_SECRET", ""), WebhookIntegrationHeader: getEnv("PATHAO_WEBHOOK_INTEGRATION_HEADER", ""), TokenEncryptionKey: getEnv("PATHAO_TOKEN_ENCRYPTION_KEY", "")}
	if enabled && (cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.Username == "" || cfg.Password == "") {
		return PathaoConfig{}, errors.New("enabled Pathao integration requires client and merchant credentials")
	}
	const sandboxBaseURL = "https://courier-api-sandbox.pathao.com"
	if enabled && cfg.BaseURL != sandboxBaseURL && (cfg.WebhookSecret == "" || cfg.TokenEncryptionKey == "") {
		return PathaoConfig{}, errors.New("enabled production Pathao integration requires webhook secret and token encryption key")
	}
	return cfg, nil
}

func loadServerConfig() (ServerConfig, error) {
	port, err := getEnvInt("PORT", 8080)
	if err != nil {
		return ServerConfig{}, err
	}

	corsOrigins := getEnvSlice("CORS_ALLOWED_ORIGINS", []string{"http://localhost:5173"})

	return ServerConfig{
		Port:               port,
		CORSAllowedOrigins: corsOrigins,
	}, nil
}

func loadAuthConfig() (AuthConfig, error) {
	jwtSecret, err := getRequiredEnv("JWT_SECRET")
	if err != nil {
		return AuthConfig{}, err
	}

	jwtTTL, err := getEnvDuration("JWT_TTL", 24*time.Hour)
	if err != nil {
		return AuthConfig{}, err
	}

	return AuthConfig{
		JWTSecret: jwtSecret,
		JWTTTL:    jwtTTL,
	}, nil
}

func loadDatabaseConfig() (DatabaseConfig, error) {
	port, err := getEnvInt("TRENDMERCH_DB_PORT", 5432)
	if err != nil {
		return DatabaseConfig{}, err
	}

	maxOpenConns, err := getEnvInt("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return DatabaseConfig{}, err
	}

	maxIdleConns, err := getEnvInt("DB_MAX_IDLE_CONNS", 10)
	if err != nil {
		return DatabaseConfig{}, err
	}

	connMaxLifetime, err := getEnvDuration("DB_CONN_MAX_LIFETIME", time.Hour)
	if err != nil {
		return DatabaseConfig{}, err
	}

	connMaxIdleTime, err := getEnvDuration("DB_CONN_MAX_IDLE_TIME", 30*time.Minute)
	if err != nil {
		return DatabaseConfig{}, err
	}

	return DatabaseConfig{
		Host:            getEnv("TRENDMERCH_DB_HOST", "localhost"),
		Port:            port,
		Name:            getEnv("TRENDMERCH_DB_DATABASE", "trendmerch"),
		Username:        getEnv("TRENDMERCH_DB_USERNAME", "trendmerch"),
		Password:        getEnv("TRENDMERCH_DB_PASSWORD", "password1234"),
		Schema:          getEnv("TRENDMERCH_DB_SCHEMA", "public"),
		SSLMode:         getEnv("TRENDMERCH_DB_SSLMODE", "disable"),
		MaxOpenConns:    maxOpenConns,
		MaxIdleConns:    maxIdleConns,
		ConnMaxLifetime: connMaxLifetime,
		ConnMaxIdleTime: connMaxIdleTime,
		URL:             os.Getenv("DATABASE_URL"),
	}, nil
}

func loadStorageConfig() (StorageConfig, error) {
	presignTTL, err := getEnvDuration("R2_PRESIGN_TTL", 15*time.Minute)
	if err != nil {
		return StorageConfig{}, err
	}

	accountID := getEnv("R2_ACCOUNT_ID", "")
	endpointURL := getEnv("R2_ENDPOINT_URL", "")
	if endpointURL == "" && accountID != "" {
		endpointURL = fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID)
	}

	return StorageConfig{
		R2AccountID:       accountID,
		R2EndpointURL:     endpointURL,
		R2AccessKeyID:     getEnv("R2_ACCESS_KEY_ID", ""),
		R2SecretAccessKey: getEnv("R2_SECRET_ACCESS_KEY", ""),
		R2Bucket:          getEnv("R2_BUCKET", ""),
		R2PublicBaseURL:   getEnv("R2_PUBLIC_BASE_URL", ""),
		R2Region:          getEnv("R2_REGION", "auto"),
		R2PresignTTL:      presignTTL,
	}, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getRequiredEnv(key string) (string, error) {
	value := os.Getenv(key)
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return value, nil
}

func getEnvInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, nil
}

func getEnvBool(key string, fallback bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean: %w", key, err)
	}
	return parsed, nil
}

func getEnvFloat64(key string, fallback float64) (float64, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number: %w", key, err)
	}
	return parsed, nil
}

func getEnvSlice(key string, fallback []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	var result []string
	for _, s := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return fallback
	}
	return result
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration: %w", key, err)
	}
	return parsed, nil
}
