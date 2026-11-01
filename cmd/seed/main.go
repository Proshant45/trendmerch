package main

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/config"
	"trendmerch-api/internal/database"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		slog.Error("default development users cannot be seeded in production; use bootstrap-admin")
		os.Exit(1)
	}

	db, err := database.New(cfg.Database)
	if err != nil {
		slog.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := admin.SeedDefaultUsers(ctx, admin.NewRepository(db.DB())); err != nil {
		slog.Error("seed default users", "error", err)
		os.Exit(1)
	}

	slog.Info("default users seeded")
}
