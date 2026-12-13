// Command resetdev drops all Alongside tables on a DEV database, then reapplies migrations.
//
// Safety: requires APP_ENV=development and RESET_DEV_DB=YES.
// Never point this at production.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/config"
	"github.com/sbalak/alongside/backend/internal/database"
)

func main() {
	if strings.TrimSpace(os.Getenv("RESET_DEV_DB")) != "YES" {
		slog.Error("refusing reset: set RESET_DEV_DB=YES to wipe a DEV database")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "err", err.Error())
		os.Exit(1)
	}
	if !strings.EqualFold(cfg.AppEnv, "development") {
		slog.Error("refusing reset: APP_ENV must be development", "appEnv", cfg.AppEnv)
		os.Exit(1)
	}
	if !cfg.DatabaseConfigured() {
		slog.Error("configuration", "err", "SQL Server settings are required")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	db, err := database.Open(ctx, cfg)
	if err != nil {
		slog.Error("database unavailable", "err", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("wiping DEV database", "host", cfg.SQLServerHost, "database", cfg.SQLServerDatabase)
	if err := dropAll(ctx, db); err != nil {
		slog.Error("wipe failed", "err", err.Error())
		os.Exit(1)
	}

	dir, err := database.MigrationsDir()
	if err != nil {
		slog.Error("migrations", "err", err.Error())
		os.Exit(1)
	}
	if err := database.ApplyMigrations(ctx, db, dir); err != nil {
		slog.Error("migrations", "err", err.Error())
		os.Exit(1)
	}
	slog.Info("DEV database reset and migrations applied")
}

func dropAll(ctx context.Context, db *sql.DB) error {
	// Drop FKs first, then tables. SchemaMigrations included so squash can re-apply 0001_mvp.
	script := `
DECLARE @sql nvarchar(max) = N'';
SELECT @sql += N'ALTER TABLE ' + QUOTENAME(OBJECT_SCHEMA_NAME(parent_object_id)) + N'.' + QUOTENAME(OBJECT_NAME(parent_object_id))
  + N' DROP CONSTRAINT ' + QUOTENAME(name) + N';'
FROM sys.foreign_keys;
EXEC sp_executesql @sql;

SET @sql = N'';
SELECT @sql += N'DROP TABLE ' + QUOTENAME(SCHEMA_NAME(schema_id)) + N'.' + QUOTENAME(name) + N';'
FROM sys.tables
WHERE schema_id = SCHEMA_ID(N'dbo');
EXEC sp_executesql @sql;
`
	_, err := db.ExecContext(ctx, script)
	if err != nil {
		return fmt.Errorf("drop all: %w", err)
	}
	return nil
}
