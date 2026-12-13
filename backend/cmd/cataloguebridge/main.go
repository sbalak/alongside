// Command cataloguebridge is a localhost-only SQL helper for the catalogue dashboard.
// It lets Next.js talk to LocalDB (Windows auth) without a native Node SQL driver.
// Bind: 127.0.0.1 only. Refuses to start unless APP_ENV=development.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sbalak/alongside/backend/internal/config"
	"github.com/sbalak/alongside/backend/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration", "err", err.Error())
		os.Exit(1)
	}
	if !strings.EqualFold(cfg.AppEnv, "development") {
		slog.Error("catalogue bridge only runs when APP_ENV=development")
		os.Exit(1)
	}
	if !cfg.DatabaseConfigured() {
		slog.Error("SQL Server settings required")
		os.Exit(1)
	}

	ctx := context.Background()
	db, err := database.Open(ctx, cfg)
	if err != nil {
		slog.Error("database", "err", err.Error())
		os.Exit(1)
	}
	defer db.Close()

	addr := strings.TrimSpace(os.Getenv("CATALOGUE_BRIDGE_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:8090"
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
		slog.Error("catalogue bridge must bind to localhost", "addr", addr)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "database": cfg.SQLServerDatabase, "host": cfg.SQLServerHost})
	})
	mux.HandleFunc("GET /stats", handleStats(db))
	mux.HandleFunc("GET /topics", handleListTopics(db))
	mux.HandleFunc("GET /titles", handleTitles(db))
	mux.HandleFunc("GET /worlds", handleWorlds(db))
	mux.HandleFunc("POST /topics/draft", handleInsertDraft(db))
	mux.HandleFunc("PATCH /topics/{id}/status", handleSetStatus(db))
	mux.HandleFunc("POST /runs", handleCreateRun(db))
	mux.HandleFunc("PATCH /runs/{id}", handleFinishRun(db))
	mux.HandleFunc("GET /runs", handleListRuns(db))

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	slog.Info("catalogue bridge listening", "addr", addr, "database", cfg.SQLServerDatabase)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("serve", "err", err.Error())
		os.Exit(1)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleStats(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var total, live, draft, withModel int
		err := db.QueryRowContext(ctx, `
			SELECT
				COUNT(*),
				COALESCE(SUM(CASE WHEN Status = 'approved' AND IsActive = 1 THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN Status = 'draft' THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN GenerationModel IS NOT NULL AND GenerationModel <> '' THEN 1 ELSE 0 END), 0)
			FROM Topics`).Scan(&total, &live, &draft, &withModel)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		byAge, err := countMap(ctx, db, `SELECT AgeWindow, COUNT(*) FROM Topics GROUP BY AgeWindow`)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		byStatus, err := countMap(ctx, db, `SELECT Status, COUNT(*) FROM Topics GROUP BY Status`)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		byWorld, err := countMap(ctx, db, `SELECT LearningWorld, COUNT(*) FROM Topics GROUP BY LearningWorld`)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{
			"total":        total,
			"liveApproved": live,
			"draft":        draft,
			"withModel":    withModel,
			"byAge":        byAge,
			"byStatus":     byStatus,
			"byWorld":      byWorld,
		})
	}
}

func countMap(ctx context.Context, db *sql.DB, q string) (map[string]int, error) {
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var key string
		var n int
		if err := rows.Scan(&key, &n); err != nil {
			return nil, err
		}
		out[key] = n
	}
	return out, rows.Err()
}

func handleListTopics(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		where := []string{"1=1"}
		args := []any{}
		i := 1
		add := func(cond, val string) {
			where = append(where, fmt.Sprintf(cond, i))
			args = append(args, val)
			i++
		}
		if v := strings.TrimSpace(q.Get("ageWindow")); v != "" {
			add("AgeWindow = @p%d", v)
		}
		if v := strings.TrimSpace(q.Get("status")); v != "" {
			add("Status = @p%d", v)
		}
		if v := strings.TrimSpace(q.Get("learningWorld")); v != "" {
			add("LearningWorld = @p%d", v)
		}
		if v := strings.TrimSpace(q.Get("q")); v != "" {
			where = append(where, fmt.Sprintf("(Title LIKE @p%d OR Subject LIKE @p%d OR Summary LIKE @p%d)", i, i, i))
			args = append(args, "%"+v+"%")
			i++
		}
		limit := 200
		if v := q.Get("limit"); v != "" {
			fmt.Sscanf(v, "%d", &limit)
		}
		if limit < 1 {
			limit = 1
		}
		if limit > 1000 {
			limit = 1000
		}
		args = append(args, limit)
		query := fmt.Sprintf(`
			SELECT TOP (@p%d)
				CONVERT(varchar(36), Id), Slug, AgeWindow, LearningWorld, Subject, Title, Summary,
				WhyReal, WhatToNotice, IsActive, Status, GenerationProvider, GenerationModel,
				CONVERT(varchar(33), GeneratedAtUtc, 127),
				CONVERT(varchar(33), CreatedAtUtc, 127),
				CONVERT(varchar(33), UpdatedAtUtc, 127)
			FROM Topics
			WHERE %s
			ORDER BY UpdatedAtUtc DESC`, i, strings.Join(where, " AND "))

		rows, err := db.QueryContext(r.Context(), query, args...)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var id, slug, age, world, subject, title, summary, status string
			var why, notice, provider, model, generated, created, updated sql.NullString
			var active bool
			if err := rows.Scan(&id, &slug, &age, &world, &subject, &title, &summary, &why, &notice, &active, &status, &provider, &model, &generated, &created, &updated); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			list = append(list, map[string]any{
				"id": id, "slug": slug, "ageWindow": age, "learningWorld": world, "subject": subject,
				"title": title, "summary": summary, "whyReal": nullStr(why), "whatToNotice": nullStr(notice),
				"isActive": active, "status": status, "generationProvider": nullStr(provider),
				"generationModel": nullStr(model), "generatedAtUtc": nullStr(generated),
				"createdAtUtc": created.String, "updatedAtUtc": updated.String,
			})
		}
		writeJSON(w, 200, map[string]any{"topics": list})
	}
}

func nullStr(v sql.NullString) any {
	if !v.Valid {
		return nil
	}
	return v.String
}

func handleTitles(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), `SELECT Title FROM Topics`)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		defer rows.Close()
		titles := []string{}
		for rows.Next() {
			var t string
			if err := rows.Scan(&t); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			titles = append(titles, t)
		}
		writeJSON(w, 200, map[string]any{"titles": titles})
	}
}

func handleWorlds(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		age := strings.TrimSpace(r.URL.Query().Get("ageWindow"))
		if age == "" {
			writeErr(w, 400, "ageWindow required")
			return
		}
		rows, err := db.QueryContext(r.Context(), `
			SELECT LearningWorld, COUNT(*)
			FROM Topics WHERE AgeWindow = @p1 AND Status <> 'rejected'
			GROUP BY LearningWorld`, age)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		defer rows.Close()
		out := map[string]int{}
		for rows.Next() {
			var world string
			var n int
			if err := rows.Scan(&world, &n); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			out[world] = n
		}
		writeJSON(w, 200, out)
	}
}

func handleInsertDraft(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			AgeWindow      string `json:"ageWindow"`
			LearningWorld  string `json:"learningWorld"`
			Subject        string `json:"subject"`
			Title          string `json:"title"`
			Summary        string `json:"summary"`
			WhyReal        string `json:"whyReal"`
			WhatToNotice   string `json:"whatToNotice"`
			Provider       string `json:"provider"`
			Model          string `json:"model"`
			Slug           string `json:"slug"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid json")
			return
		}
		id := uuid.New()
		now := time.Now().UTC()
		_, err := db.ExecContext(r.Context(), `
			INSERT INTO Topics (
				Id, Slug, AgeWindow, LearningWorld, Subject, Title, Summary, WhyReal, WhatToNotice,
				IsActive, Status, GenerationProvider, GenerationModel, GeneratedAtUtc, CreatedAtUtc, UpdatedAtUtc
			) VALUES (
				@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9,
				0, 'draft', @p10, @p11, @p12, @p13, @p14
			)`, id, body.Slug, body.AgeWindow, body.LearningWorld, clip(body.Subject, 100), clip(body.Title, 200),
			clip(body.Summary, 500), nullIfEmpty(clip(body.WhyReal, 500)), nullIfEmpty(clip(body.WhatToNotice, 500)),
			body.Provider, body.Model, now, now, now)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"id": id.String(), "slug": body.Slug})
	}
}

func handleSetStatus(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var body struct {
			Status string `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid json")
			return
		}
		active := body.Status == "approved"
		_, err := db.ExecContext(r.Context(), `
			UPDATE Topics SET Status = @p1, IsActive = @p2, UpdatedAtUtc = @p3 WHERE Id = @p4`,
			body.Status, active, time.Now().UTC(), id)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

func handleCreateRun(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			AgeWindow   string `json:"ageWindow"`
			TargetCount int    `json:"targetCount"`
			Provider    string `json:"provider"`
			Model       string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid json")
			return
		}
		id := uuid.New()
		_, err := db.ExecContext(r.Context(), `
			INSERT INTO TopicGenerationRuns (
				Id, AgeWindow, TargetCount, CreatedCount, SkippedSimilar, Provider, Model,
				PromptTokens, CompletionTokens, TotalTokens, Status, CreatedAtUtc
			) VALUES (@p1, @p2, @p3, 0, 0, @p4, @p5, 0, 0, 0, 'running', @p6)`,
			id, body.AgeWindow, body.TargetCount, body.Provider, body.Model, time.Now().UTC())
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"id": id.String()})
	}
}

func handleFinishRun(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var body struct {
			CreatedCount     int     `json:"createdCount"`
			SkippedSimilar   int     `json:"skippedSimilar"`
			PromptTokens     int     `json:"promptTokens"`
			CompletionTokens int     `json:"completionTokens"`
			TotalTokens      int     `json:"totalTokens"`
			Status           string  `json:"status"`
			ErrorMessage     *string `json:"errorMessage"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, 400, "invalid json")
			return
		}
		_, err := db.ExecContext(r.Context(), `
			UPDATE TopicGenerationRuns SET
				CreatedCount = @p1, SkippedSimilar = @p2, PromptTokens = @p3,
				CompletionTokens = @p4, TotalTokens = @p5, Status = @p6,
				ErrorMessage = @p7, CompletedAtUtc = @p8
			WHERE Id = @p9`,
			body.CreatedCount, body.SkippedSimilar, body.PromptTokens, body.CompletionTokens,
			body.TotalTokens, body.Status, body.ErrorMessage, time.Now().UTC(), id)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

func handleListRuns(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := 20
		if v := r.URL.Query().Get("limit"); v != "" {
			fmt.Sscanf(v, "%d", &limit)
		}
		rows, err := db.QueryContext(r.Context(), `
			SELECT TOP (@p1)
				CONVERT(varchar(36), Id), AgeWindow, TargetCount, CreatedCount, SkippedSimilar,
				Provider, Model, PromptTokens, CompletionTokens, TotalTokens, Status, ErrorMessage,
				CONVERT(varchar(33), CreatedAtUtc, 127),
				CONVERT(varchar(33), CompletedAtUtc, 127)
			FROM TopicGenerationRuns
			ORDER BY CreatedAtUtc DESC`, limit)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var id, age, provider, model, status string
			var errMsg, created, completed sql.NullString
			var target, createdN, skipped, prompt, completion, total int
			if err := rows.Scan(&id, &age, &target, &createdN, &skipped, &provider, &model, &prompt, &completion, &total, &status, &errMsg, &created, &completed); err != nil {
				writeErr(w, 500, err.Error())
				return
			}
			list = append(list, map[string]any{
				"id": id, "ageWindow": age, "targetCount": target, "createdCount": createdN,
				"skippedSimilar": skipped, "provider": provider, "model": model,
				"promptTokens": prompt, "completionTokens": completion, "totalTokens": total,
				"status": status, "errorMessage": nullStr(errMsg),
				"createdAtUtc": created.String, "completedAtUtc": nullStr(completed),
			})
		}
		writeJSON(w, 200, map[string]any{"runs": list})
	}
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
