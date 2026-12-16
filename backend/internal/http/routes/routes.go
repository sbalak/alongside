// Package routes registers the HTTP endpoints.
package routes

import (
	"net/http"

	"github.com/sbalak/alongside/backend/internal/config"
	"github.com/sbalak/alongside/backend/internal/family"
	"github.com/sbalak/alongside/backend/internal/http/handlers"
	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/journal"
	"github.com/sbalak/alongside/backend/internal/lessons"
	"github.com/sbalak/alongside/backend/internal/mail"
	"github.com/sbalak/alongside/backend/internal/topics"
)

// New returns the API routes.
// Health and readiness stay at the root. Family routes live under /api/v1.
// accounts is nil when the database did not open.
func New(
	cfg config.Config,
	db handlers.Pinger,
	accounts *family.Service,
	topicSvc *topics.Service,
	lessonSvc *lessons.Service,
	journalSvc *journal.Service,
	mailer mail.Sender,
) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.Health)
	mux.HandleFunc("GET /ready", handlers.Ready(cfg.DatabaseConfigured(), db))
	cookies := middleware.CookieOptions{
		Secure: cfg.AppEnv != "development",
		Domain: cfg.CookieDomain,
	}
	if accounts != nil {
		mux.HandleFunc("POST /api/v1/auth/register", handlers.Register(accounts))
		mux.HandleFunc("POST /api/v1/auth/login", handlers.Login(accounts))
		mux.HandleFunc("POST /api/v1/auth/logout", handlers.Logout(accounts, cookies))
		allowDebugLink := cfg.AppEnv == "development" && cfg.EmailProvider == "console"
		mux.HandleFunc("POST /api/v1/auth/magic-link", handlers.RequestMagicLink(accounts, mailer, cfg.AppPublicURL, allowDebugLink))
		mux.HandleFunc("POST /api/v1/auth/verify", handlers.VerifyMagicLink(accounts, cookies))
		if cfg.DevAuthEnabled {
			mux.HandleFunc("POST /api/v1/dev/session", handlers.DevSession(accounts, cookies))
		}
		mux.HandleFunc("GET /api/v1/me", handlers.Me(accounts))
		mux.HandleFunc("GET /api/v1/family", handlers.GetFamily(accounts))
		mux.HandleFunc("PATCH /api/v1/family", handlers.PatchFamily(accounts))
		mux.HandleFunc("GET /api/v1/family/members", handlers.ListFamilyMembers(accounts))
		mux.HandleFunc("GET /api/v1/family/invites", handlers.ListParentInvites(accounts))
		mux.HandleFunc("POST /api/v1/family/invites", handlers.CreateParentInvite(accounts))
		mux.HandleFunc("DELETE /api/v1/family/invites/{inviteId}", handlers.RevokeParentInvite(accounts))
		mux.HandleFunc("GET /api/v1/children", handlers.ListChildren(accounts))
		mux.HandleFunc("POST /api/v1/children", handlers.CreateChild(accounts))
		mux.HandleFunc("GET /api/v1/children/{childId}", handlers.GetChild(accounts))
		mux.HandleFunc("PATCH /api/v1/children/{childId}", handlers.PatchChild(accounts))
		mux.HandleFunc("GET /api/v1/children/{childId}/interests", handlers.ListInterests(accounts))
		mux.HandleFunc("POST /api/v1/children/{childId}/interests", handlers.CreateInterest(accounts))
		mux.HandleFunc("PATCH /api/v1/children/{childId}/interests/{interestId}", handlers.PatchInterest(accounts))
		mux.HandleFunc("DELETE /api/v1/children/{childId}/interests/{interestId}", handlers.DeleteInterest(accounts))
		mux.HandleFunc("GET /api/v1/children/{childId}/rhythm", handlers.GetRhythm(accounts))
		mux.HandleFunc("PUT /api/v1/children/{childId}/rhythm", handlers.PutRhythm(accounts))
		if topicSvc != nil {
			mux.HandleFunc("GET /api/v1/children/{childId}/today", handlers.GetToday(topicSvc))
			mux.HandleFunc("GET /api/v1/children/{childId}/today/candidates", handlers.GetTodayCandidates(topicSvc))
			mux.HandleFunc("POST /api/v1/children/{childId}/today/action", handlers.PostTodayAction(topicSvc))
			mux.HandleFunc("POST /api/v1/children/{childId}/today/another", handlers.PostTodayAnother(topicSvc))
			mux.HandleFunc("POST /api/v1/children/{childId}/today/choose", handlers.PostTodayChoose(topicSvc))
		}
		if lessonSvc != nil {
			mux.HandleFunc("GET /api/v1/topics/{topicId}/lesson", handlers.GetLesson(lessonSvc, topicSvc))
			mux.HandleFunc("POST /api/v1/topics/{topicId}/lesson/refresh", handlers.RefreshLesson(lessonSvc, cfg.AppEnv == "development"))
		}
		if journalSvc != nil {
			mux.HandleFunc("GET /api/v1/children/{childId}/journey", handlers.GetJourney(journalSvc))
			mux.HandleFunc("GET /api/v1/children/{childId}/journal", handlers.ListJournal(journalSvc))
			mux.HandleFunc("POST /api/v1/children/{childId}/journal", handlers.CreateJournalEntry(journalSvc))
			mux.HandleFunc("GET /api/v1/children/{childId}/journal/{entryId}", handlers.GetJournalEntry(journalSvc))
			mux.HandleFunc("PATCH /api/v1/children/{childId}/journal/{entryId}", handlers.PatchJournalEntry(journalSvc))
			mux.HandleFunc("DELETE /api/v1/children/{childId}/journal/{entryId}", handlers.DeleteJournalEntry(journalSvc))
		}
	}
	var sessions middleware.SessionTokens
	if accounts != nil {
		sessions = accounts
	}
	return middleware.CORS(cfg.CORSOrigins, middleware.RequireParent(cfg.DevAuthEnabled, sessions, mux))
}
