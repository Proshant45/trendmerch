package database

import (
	"context"
	"log"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"trendmerch-api/internal/config"
)

func mustStartPostgresContainer() (config.DatabaseConfig, func(context.Context, ...testcontainers.TerminateOption) error, error) {
	var (
		dbName = "database"
		dbPwd  = "password"
		dbUser = "user"
	)

	dbContainer, err := postgres.Run(
		context.Background(),
		"postgres:latest",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPwd),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		return config.DatabaseConfig{}, nil, err
	}

	dbHost, err := dbContainer.Host(context.Background())
	if err != nil {
		return config.DatabaseConfig{}, dbContainer.Terminate, err
	}

	dbPort, err := dbContainer.MappedPort(context.Background(), "5432/tcp")
	if err != nil {
		return config.DatabaseConfig{}, dbContainer.Terminate, err
	}

	port, err := strconv.Atoi(dbPort.Port())
	if err != nil {
		return config.DatabaseConfig{}, dbContainer.Terminate, err
	}

	return config.DatabaseConfig{
		Host:            dbHost,
		Port:            port,
		Name:            dbName,
		Username:        dbUser,
		Password:        dbPwd,
		Schema:          "public",
		SSLMode:         "disable",
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 30 * time.Minute,
	}, dbContainer.Terminate, nil
}

var testConfig config.DatabaseConfig

func TestMain(m *testing.M) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		os.Exit(m.Run())
	}

	cfg, teardown, err := mustStartPostgresContainer()
	if err != nil {
		log.Fatalf("could not start postgres container: %v", err)
	}
	testConfig = cfg

	code := m.Run()

	if teardown != nil {
		if err := teardown(context.Background()); err != nil {
			log.Printf("could not teardown postgres container: %v", err)
			if code == 0 {
				code = 1
			}
		}
	}

	os.Exit(code)
}

func requireIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("requires PostgreSQL via Testcontainers; run with RUN_INTEGRATION=1")
	}
}

func TestNew(t *testing.T) {
	requireIntegration(t)

	srv, err := New(testConfig)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if srv == nil {
		t.Fatal("New() returned nil")
	}
	_ = srv.Close()
}

func TestHealth(t *testing.T) {
	requireIntegration(t)

	srv, err := New(testConfig)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer srv.Close()

	stats := srv.Health()

	if stats["status"] != "up" {
		t.Fatalf("expected status to be up, got %s", stats["status"])
	}

	if _, ok := stats["error"]; ok {
		t.Fatalf("expected error not to be present")
	}

	if stats["message"] != "It's healthy" {
		t.Fatalf("expected message to be 'It's healthy', got %s", stats["message"])
	}
}

func TestClose(t *testing.T) {
	requireIntegration(t)

	srv, err := New(testConfig)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if srv.Close() != nil {
		t.Fatalf("expected Close() to return nil")
	}
}
