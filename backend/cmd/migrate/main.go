// Command migrate applies SQL files in migrations/.
// The API does not migrate on startup.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/sbalak/alongside/backend/internal/config"
	"github.com/sbalak/alongside/backend/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "err", err.Error())
		os.Exit(1)
	}
	if !cfg.DatabaseConfigured() {
		slog.Error("configuration", "err", "SQL Server settings are required to migrate")
		os.Exit(1)
	}
	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		slog.Error("database unavailable", "err", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	dir, err := database.MigrationsDir()
	if err != nil {
		slog.Error("migrations", "err", err.Error())
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := database.ApplyMigrations(ctx, db, dir); err != nil {
		slog.Error("migrations", "err", err.Error())
		os.Exit(1)
	}
	slog.Info("migrations applied")
}
