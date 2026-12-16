// Command api is the HTTP server for The World with Me.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/sbalak/alongside/backend/internal/config"
	"github.com/sbalak/alongside/backend/internal/database"
	"github.com/sbalak/alongside/backend/internal/drawings"
	"github.com/sbalak/alongside/backend/internal/family"
	"github.com/sbalak/alongside/backend/internal/http/handlers"
	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/http/routes"
	"github.com/sbalak/alongside/backend/internal/journal"
	"github.com/sbalak/alongside/backend/internal/lessons"
	"github.com/sbalak/alongside/backend/internal/mail"
	"github.com/sbalak/alongside/backend/internal/topics"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "err", err.Error())
		os.Exit(1)
	}
	if err := cfg.ValidateForAPI(); err != nil {
		slog.Error("configuration", "err", err.Error())
		os.Exit(1)
	}

	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)
	mailer, err := mail.NewSender(cfg.EmailProvider, cfg.ResendAPIKey, cfg.EmailFrom)
	if err != nil {
		logger.Error("mail configuration", "err", err.Error())
		os.Exit(1)
	}

	var ping handlers.Pinger
	var accounts *family.Service
	var topicSvc *topics.Service
	var lessonSvc *lessons.Service
	var journalSvc *journal.Service
	if cfg.DatabaseConfigured() {
		db, err := database.NewPool(context.Background(), cfg)
		if err != nil {
			logger.Error("database unavailable", "err", err.Error())
			os.Exit(1)
		}
		defer db.Close()
		ping = db
		accounts = family.NewService(family.NewSQLStore(db))
		topicStore := topics.NewSQLStore(db)
		topicSvc = topics.NewService(topicStore, accounts)
		var generator lessons.LessonGenerator = lessons.MockGenerator{}
		switch cfg.AIProvider {
		case "openai":
			generator = lessons.NewOpenAIGenerator(cfg.AIAPIKey, cfg.AIModel)
		case "azure_openai":
			generator = lessons.NewAzureResponsesGenerator(cfg.AIBaseURL, cfg.AIAPIKey, cfg.AIModel)
		}
		lessonSvc = lessons.NewService(lessons.NewSQLStore(db), topicStore, generator, cfg.LessonPromptVersion)
		lessonSvc.SetRefreshPolicy(cfg.LessonMaxAgeMonths, cfg.LessonFeedbackRefreshCount)
		if cfg.DrawingStorageAccount != "" {
			blobs, err := drawings.NewAzureBlobs(cfg.DrawingStorageAccount, cfg.DrawingContainer)
			if err != nil {
				logger.Error("ink drawings", "err", err.Error())
				os.Exit(1)
			}
			lessonSvc.SetDrawings(drawings.NewService(
				topicStore,
				drawings.NewPlanner(cfg.AIBaseURL, cfg.AIAPIKey, cfg.AIModel),
				drawings.NewRenderer(cfg.ImageBaseURL, cfg.ImageAPIKey, cfg.ImageModel),
				blobs,
			))
			logger.Info("ink drawings enabled", "account", cfg.DrawingStorageAccount, "container", cfg.DrawingContainer)
		}
		journalSvc = journal.NewService(journal.NewSQLStore(db), accounts)
		logger.Info("database connected", "auth", cfg.SQLServerAuth)
	} else {
		logger.Error("configuration", "err", "SQL Server settings are required")
		os.Exit(1)
	}
	handler := middleware.RequestID(middleware.LogRequests(logger, routes.New(cfg, ping, accounts, topicSvc, lessonSvc, journalSvc, mailer)))

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      180 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	logger.Info("api listening", "addr", server.Addr, "env", cfg.AppEnv, "ai_provider", cfg.AIProvider, "email_provider", cfg.EmailProvider)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server stopped", "err", err.Error())
		os.Exit(1)
	}
}

func newLogger(level string) *slog.Logger {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel}))
}
