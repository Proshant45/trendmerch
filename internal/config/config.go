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
	Server   ServerConfig
	Auth     AuthConfig
	Database DatabaseConfig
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

	return Config{
		Server:   server,
		Auth:     auth,
		Database: database,
	}, nil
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
