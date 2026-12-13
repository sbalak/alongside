// Command seedtopics loads approved topic markdown files into SQL Server.
// Draft and rejected files are skipped.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/sbalak/alongside/backend/internal/config"
	"github.com/sbalak/alongside/backend/internal/database"
	"github.com/sbalak/alongside/backend/internal/topics"
)

func main() {
	defaultDir := filepath.Join("..", "alongside-client", "topics")
	if env := os.Getenv("TOPICS_DIR"); env != "" {
		defaultDir = env
	}
	dir := flag.String("dir", defaultDir, "path to topics catalogue directory")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "err", err.Error())
		os.Exit(1)
	}
	if !cfg.DatabaseConfigured() {
		slog.Error("configuration", "err", "SQL Server settings are required to seed topics")
		os.Exit(1)
	}

	approved, err := topics.LoadApprovedFromDir(*dir)
	if err != nil {
		slog.Error("load topics", "err", err.Error())
		os.Exit(1)
	}
	if len(approved) == 0 {
		slog.Info("no approved topics found", "dir", *dir)
		return
	}

	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		slog.Error("database unavailable", "err", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	store := topics.NewSQLStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	now := time.Now().UTC()
	for _, topic := range approved {
		if err := store.UpsertTopic(ctx, topic, now); err != nil {
			slog.Error("upsert topic", "slug", topic.Slug, "err", err.Error())
			os.Exit(1)
		}
	}
	slog.Info("approved topics seeded", "count", len(approved))
}
