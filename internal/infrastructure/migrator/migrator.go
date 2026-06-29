package migrator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const (
	defaultDirectory = "migrations"
	defaultTimeout   = 30 * time.Second

	dbName                = "mysql"
	maxOpenConnections    = 1
	maxIdleConnections    = 1
	connectionMaxLifetime = 0
)

type Config struct {
	DSN         string
	Directory   string
	WaitTimeout time.Duration
	Logger      *slog.Logger
}

type Runner struct {
	db          *sql.DB
	directory   string
	waitTimeout time.Duration
	logger      *slog.Logger
}

func New(cfg Config) (*Runner, error) {
	if cfg.DSN == "" {
		return nil, fmt.Errorf("mysql dsn is required")
	}
	if cfg.Directory == "" {
		cfg.Directory = defaultDirectory
	}
	if cfg.WaitTimeout <= 0 {
		cfg.WaitTimeout = defaultTimeout
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	db, err := sql.Open(dbName, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConnections)
	db.SetMaxIdleConns(maxIdleConnections)
	db.SetConnMaxLifetime(connectionMaxLifetime)

	return &Runner{
		db:          db,
		directory:   cfg.Directory,
		waitTimeout: cfg.WaitTimeout,
		logger:      cfg.Logger,
	}, nil
}

func (r *Runner) Close() error {
	return r.db.Close()
}

func (r *Runner) Up(ctx context.Context) error {
	waitCtx, cancel := context.WithTimeout(ctx, r.waitTimeout)
	defer cancel()

	if err := r.waitDB(waitCtx); err != nil {
		return fmt.Errorf("wait mysql: %w", err)
	}

	driver, err := migratemysql.WithInstance(r.db, &migratemysql.Config{})
	if err != nil {
		return fmt.Errorf("create mysql migrate driver: %w", err)
	}

	sourceURL, err := migrationSourceURL(r.directory)
	if err != nil {
		return err
	}

	migrator, err := migrate.NewWithDatabaseInstance(
		sourceURL,
		dbName,
		driver,
	)
	if err != nil {
		return fmt.Errorf("create migrate instance: %w", err)
	}

	defer func() {
		sourceErr, databaseErr := migrator.Close()
		if sourceErr != nil {
			r.logger.Warn("close migrate source", slog.String("error", sourceErr.Error()))
		}
		if databaseErr != nil {
			r.logger.Warn("close migrate database", slog.String("error", databaseErr.Error()))
		}
	}()

	if err = migrator.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			r.logger.Info("no migrations to apply")
			return nil
		}

		return fmt.Errorf("apply migrations: %w", err)
	}

	version, dirty, err := migrator.Version()
	if err != nil {
		return fmt.Errorf("read migration version: %w", err)
	}

	r.logger.Info(
		"migrations applied",
		slog.Uint64("version", uint64(version)),
		slog.Bool("dirty", dirty),
	)

	return nil
}

func (r *Runner) waitDB(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		if err := r.db.PingContext(ctx); err == nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func migrationSourceURL(directory string) (string, error) {
	absDir, err := filepath.Abs(directory)
	if err != nil {
		return "", fmt.Errorf("resolve migrations dir: %w", err)
	}

	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(absDir)}).String(), nil
}
