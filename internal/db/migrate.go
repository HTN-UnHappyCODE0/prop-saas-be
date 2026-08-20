package db

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/HTN-UnHappyCODE0/prop-saas-be/migrations"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// RunMigrations tự động áp dụng toàn bộ 7 file migration nhúng vào database
func RunMigrations(databaseURL string) error {
	dbConn, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("failed to open db for migration: %w", err)
	}
	defer dbConn.Close()

	// Đợi Database sẵn sàng kết nối tối đa 30 giây (Retry Loop)
	var pingErr error
	for i := 1; i <= 6; i++ {
		pingErr = dbConn.Ping()
		if pingErr == nil {
			break
		}
		slog.Warn("Waiting for PostgreSQL to be ready for migrations...", "attempt", i, "error", pingErr)
		time.Sleep(3 * time.Second)
	}
	if pingErr != nil {
		return fmt.Errorf("database not reachable after retries: %w", pingErr)
	}

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	slog.Info("Running embedded database migrations into PostgreSQL...")
	if err := goose.Up(dbConn, "."); err != nil {
		return fmt.Errorf("failed to run goose migrations: %w", err)
	}

	slog.Info("All database migrations applied successfully! (tables created: tenants, users, buildings, rooms, contracts, meter_readings, invoices)")
	return nil
}
