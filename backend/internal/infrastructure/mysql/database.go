package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/yl1664907302/alertflow/backend/internal/config"
)

func OpenDatabase(ctx context.Context, cfg config.DatabaseConfig) (*sql.DB, error) {
	if cfg.Driver != "mysql" {
		return nil, fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}
	if cfg.MySQLDSN == "" {
		return nil, fmt.Errorf("mysql dsn is required")
	}

	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTimeSec) * time.Second)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeSec) * time.Second)

	if err := pingWithRetry(ctx, db, cfg); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func pingWithRetry(ctx context.Context, db *sql.DB, cfg config.DatabaseConfig) error {
	attempts := cfg.StartupMaxRetries
	if attempts < 1 {
		attempts = 1
	}
	interval := time.Duration(cfg.StartupRetryIntervalSec) * time.Second
	pingTimeout := time.Duration(cfg.PingTimeoutSec) * time.Second

	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		pingCtx := ctx
		cancel := func() {}
		if pingTimeout > 0 {
			pingCtx, cancel = context.WithTimeout(ctx, pingTimeout)
		}
		lastErr = db.PingContext(pingCtx)
		cancel()
		if lastErr == nil {
			return nil
		}
		if ctx.Err() != nil {
			return fmt.Errorf("ping mysql: %w", ctx.Err())
		}
		if attempt == attempts-1 || interval <= 0 {
			break
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("ping mysql: %w", ctx.Err())
		case <-time.After(interval):
		}
	}
	return fmt.Errorf("ping mysql: %w", lastErr)
}
