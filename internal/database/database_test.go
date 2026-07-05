package database

import (
	"context"
	"log"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func mustStartPostgresContainer() (Config, func(context.Context, ...testcontainers.TerminateOption) error, error) {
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
		return Config{}, nil, err
	}

	dbHost, err := dbContainer.Host(context.Background())
	if err != nil {
		return Config{}, dbContainer.Terminate, err
	}

	dbPort, err := dbContainer.MappedPort(context.Background(), "5432/tcp")
	if err != nil {
		return Config{}, dbContainer.Terminate, err
	}

	port, err := strconv.Atoi(dbPort.Port())
	if err != nil {
		return Config{}, dbContainer.Terminate, err
	}

	return Config{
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

var testConfig Config

func TestMain(m *testing.M) {
	cfg, teardown, err := mustStartPostgresContainer()
	if err != nil {
		log.Fatalf("could not start postgres container: %v", err)
	}
	testConfig = cfg

	m.Run()

	if teardown != nil && teardown(context.Background()) != nil {
		log.Fatalf("could not teardown postgres container: %v", err)
	}
}

func TestNew(t *testing.T) {
	ResetForTest()
	srv, err := NewWithConfig(testConfig)
	if err != nil {
		t.Fatalf("NewWithConfig() error = %v", err)
	}
	if srv == nil {
		t.Fatal("NewWithConfig() returned nil")
	}
	_ = srv.Close()
}

func TestHealth(t *testing.T) {
	ResetForTest()
	srv, err := NewWithConfig(testConfig)
	if err != nil {
		t.Fatalf("NewWithConfig() error = %v", err)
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
	ResetForTest()
	srv, err := NewWithConfig(testConfig)
	if err != nil {
		t.Fatalf("NewWithConfig() error = %v", err)
	}

	if srv.Close() != nil {
		t.Fatalf("expected Close() to return nil")
	}
}
