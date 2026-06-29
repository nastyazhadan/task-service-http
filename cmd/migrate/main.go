package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/nastyazhadan/task-service/internal/config"
	"github.com/nastyazhadan/task-service/internal/infrastructure/migrator"
)

const (
	configEnv     = "APP_CONFIG_PATH"
	migrationsEnv = "MIGRATIONS_DIR"
	migrationsDir = "migrations"
	timeout       = 30 * time.Second
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load(os.Getenv(configEnv))
	if err != nil {
		logger.Error("load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	runner, err := migrator.New(migrator.Config{
		DSN:         cfg.MySQL.DSN,
		Directory:   getEnv(migrationsEnv, migrationsDir),
		WaitTimeout: timeout,
		Logger:      logger,
	})
	if err != nil {
		logger.Error("create migrator", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if err = runner.Close(); err != nil {
			logger.Warn("close migrator", slog.String("error", err.Error()))
		}
	}()

	if err = runner.Up(context.Background()); err != nil {
		logger.Error("run migrations", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
