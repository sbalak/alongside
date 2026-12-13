package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
	"github.com/sbalak/alongside/backend/internal/http/middleware"
	"github.com/sbalak/alongside/backend/internal/http/response"
	"github.com/sbalak/alongside/backend/internal/mail"
)

var (
	devSignInLimit = newLimiter(30, 10*time.Minute)
	authLimit      = newLimiter(20, time.Minute)
	magicLinkLimit = newLimiter(10, 10*time.Minute)
)

func authResult(token string, parent family.Parent) map[string]any {
	data := accountData(parent)
	data["token"] = token
	return data
}

// Register creates a password account and returns a Bearer session token.
func Register(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authLimit.allow(r.RemoteAddr, time.Now()) {
			response.Error(w, http.StatusTooManyRequests, "RATE_LIMITED", "Please wait a moment and try again.")
			return
		}
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
			TimeZone string `json:"timeZone"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		token, parent, err := accounts.Register(r.Context(), body.Email, body.Password, body.TimeZone)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		response.JSON(w, http.StatusCreated, authResult(token, parent))
	}
}

// Login verifies email/password and returns a Bearer session token.
func Login(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authLimit.allow(r.RemoteAddr, time.Now()) {
			response.Error(w, http.StatusTooManyRequests, "RATE_LIMITED", "Please wait a moment and try again.")
			return
		}
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
			TimeZone string `json:"timeZone"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		token, parent, err := accounts.Login(r.Context(), body.Email, body.Password, body.TimeZone)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		response.JSON(w, http.StatusOK, authResult(token, parent))
	}
}

// DevSession creates or retrieves a development parent and returns a Bearer token.
// Only registered when DEV_AUTH_ENABLED is true.
func DevSession(accounts *family.Service, cookies middleware.CookieOptions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !devSignInLimit.allow(r.RemoteAddr, time.Now()) {
			response.Error(w, http.StatusTooManyRequests, "RATE_LIMITED", "Please wait a moment and try again.")
			return
		}
		var body struct {
			Email       string `json:"email"`
			DisplayName string `json:"displayName"`
			TimeZone    string `json:"timeZone"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		token, parent, err := accounts.BeginDevSession(r.Context(), body.Email, body.DisplayName, body.TimeZone)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		middleware.SetSession(w, token, cookies)
		response.JSON(w, http.StatusOK, authResult(token, parent))
	}
}

// RequestMagicLink emails a one-time sign-in link. The response never reveals whether the email exists.
func RequestMagicLink(accounts *family.Service, send mail.Sender, appPublicURL string, allowDebugLink bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !magicLinkLimit.allow(r.RemoteAddr, time.Now()) {
			response.Error(w, http.StatusTooManyRequests, "RATE_LIMITED", "Please wait a moment and try again.")
			return
		}
		var body struct {
			Email    string `json:"email"`
			TimeZone string `json:"timeZone"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		token, err := accounts.IssueMagicLink(r.Context(), body.Email, body.TimeZone)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		verifyURL := strings.TrimRight(appPublicURL, "/") + "/auth/verify?token=" + token
		if err := send.Send(r.Context(), mail.Message{
			To:      strings.ToLower(strings.TrimSpace(body.Email)),
			Subject: "Your sign-in link for The World with Me",
			Text: "Open this link to sign in. It expires in 15 minutes and can be used once.\n\n" +
				verifyURL +
				"\n\nIf you did not ask for this, you can ignore the message.",
		}); err != nil {
			response.Error(w, http.StatusInternalServerError, "INTERNAL", "We could not send the sign-in email. Please try again.")
			return
		}
		payload := map[string]any{"sent": true}
		if allowDebugLink {
			payload["debugLink"] = verifyURL
		}
		response.JSON(w, http.StatusOK, payload)
	}
}

// VerifyMagicLink consumes a one-time token and sets the session cookie.
func VerifyMagicLink(accounts *family.Service, cookies middleware.CookieOptions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !magicLinkLimit.allow(r.RemoteAddr, time.Now()) {
			response.Error(w, http.StatusTooManyRequests, "RATE_LIMITED", "Please wait a moment and try again.")
			return
		}
		var body struct {
			Token string `json:"token"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		token, parent, err := accounts.CompleteMagicLink(r.Context(), body.Token)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		middleware.SetSession(w, token, cookies)
		response.JSON(w, http.StatusOK, accountData(parent))
	}
}

// Logout clears the Bearer session when a token is present. Always succeeds for the client.
func Logout(accounts *family.Service, cookies middleware.CookieOptions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_ = accounts.EndSession(r.Context(), middleware.SessionToken(r))
		middleware.ClearSession(w, cookies)
		response.JSON(w, http.StatusOK, map[string]bool{"signedOut": true})
	}
}

// Me returns the signed-in parent and family.
func Me(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		current, err := accounts.CurrentParent(r.Context(), parent.ID)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, accountData(current))
	}
}

// GetFamily returns the signed-in parent's family.
func GetFamily(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := currentParent(w, r, accounts)
		if !ok {
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"family": familyData(parent)})
	}
}

// PatchFamily updates the family name and timezone.
func PatchFamily(accounts *family.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parent, ok := middleware.ParentFromContext(r.Context())
		if !ok {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		var body struct {
			Name     *string `json:"name"`
			TimeZone string  `json:"timeZone"`
		}
		if err := readJSON(r, &body); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Please check the supplied details.")
			return
		}
		updated, err := accounts.UpdateFamily(r.Context(), parent.ID, body.Name, body.TimeZone)
		if err != nil {
			writeFamilyError(w, err)
			return
		}
		response.JSON(w, http.StatusOK, map[string]any{"family": familyData(updated)})
	}
}

func currentParent(w http.ResponseWriter, r *http.Request, accounts *family.Service) (family.Parent, bool) {
	parent, ok := middleware.ParentFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
		return family.Parent{}, false
	}
	current, err := accounts.CurrentParent(r.Context(), parent.ID)
	if err != nil {
		writeFamilyError(w, err)
		return family.Parent{}, false
	}
	return current, true
}

func accountData(parent family.Parent) map[string]any {
	return map[string]any{
		"parent": parentData(parent),
		"family": familyData(parent),
	}
}

func parentData(parent family.Parent) map[string]any {
	var display any
	if parent.DisplayName != "" {
		display = parent.DisplayName
	}
	role := parent.Role
	if role == "" {
		role = "owner"
	}
	return map[string]any{
		"id":          parent.ID,
		"email":       parent.Email,
		"displayName": display,
		"role":        role,
	}
}

func familyData(parent family.Parent) map[string]any {
	var name any
	if parent.FamilyName != "" {
		name = parent.FamilyName
	}
	return map[string]any{
		"id":       parent.FamilyID,
		"name":     name,
		"timeZone": parent.TimeZone,
	}
}

func readJSON(r *http.Request, dest any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<16)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dest); err != nil {
		return err
	}
	return nil
}

func writeFamilyError(w http.ResponseWriter, err error) {
	var validation family.ValidationError
	switch {
	case errors.As(err, &validation):
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", validation.Message)
	case errors.Is(err, family.ErrConflict):
		response.Error(w, http.StatusConflict, "CONFLICT", "An account with this email already exists. Please sign in.")
	case errors.Is(err, family.ErrPasswordSetupRequired):
		response.Error(w, http.StatusForbidden, "PASSWORD_SETUP_REQUIRED", "Create a password for this email using Create account.")
	case errors.Is(err, family.ErrNotFound):
		response.Error(w, http.StatusNotFound, "NOT_FOUND", "That could not be found.")
	case errors.Is(err, family.ErrUnauthenticated):
		response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
	default:
		response.Error(w, http.StatusInternalServerError, "INTERNAL", "Something went wrong. Please try again.")
	}
}

type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: map[string][]time.Time{}}
}

func (l *limiter) allow(key string, now time.Time) bool {
	if key == "" {
		key = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var fresh []time.Time
	for _, hit := range l.hits[key] {
		if now.Sub(hit) < l.window {
			fresh = append(fresh, hit)
		}
	}
	if len(fresh) >= l.max {
		l.hits[key] = fresh
		return false
	}
	l.hits[key] = append(fresh, now)
	return true
}
