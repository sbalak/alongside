// Package handlers contains HTTP handlers for the API.
package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/sbalak/alongside/backend/internal/http/response"
)

// HealthData is the body of GET /health.
type HealthData struct {
	Status string `json:"status"`
}

// ReadyData is the body of GET /ready.
type ReadyData struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Pinger is the database check used by readiness.
// A nil Pinger means no pool was opened.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// Health reports that the process is running.
// It does not check SQL Server.
func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use GET.")
		return
	}
	response.JSON(w, http.StatusOK, HealthData{Status: "ok"})
}

// Ready reports whether the API can serve family data.
// configured is false when no SQL Server settings were supplied.
// A nil database means the settings exist but the pool did not open.
func Ready(configured bool, db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use GET.")
			return
		}
		if !configured {
			response.JSON(w, http.StatusServiceUnavailable, ReadyData{
				Status:   "not_ready",
				Database: "not_configured",
			})
			return
		}
		if db == nil {
			response.JSON(w, http.StatusServiceUnavailable, ReadyData{
				Status:   "not_ready",
				Database: "unavailable",
			})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			response.JSON(w, http.StatusServiceUnavailable, ReadyData{
				Status:   "not_ready",
				Database: "unavailable",
			})
			return
		}
		response.JSON(w, http.StatusOK, ReadyData{
			Status:   "ready",
			Database: "connected",
		})
	}
}
