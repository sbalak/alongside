package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/family"
	"github.com/sbalak/alongside/backend/internal/http/response"
)

type parentContextKey struct{}

const sessionCookie = "alongside_session"

// SessionTokens resolves the parent for a session token.
type SessionTokens interface {
	ParentFromToken(ctx context.Context, token string) (family.Parent, error)
}

// RequireParent allows health probes and public auth endpoints through.
// Every other /api route needs a valid Bearer (or legacy cookie) session.
func RequireParent(devEnabled bool, sessions SessionTokens, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if sessions == nil {
			response.Error(w, http.StatusServiceUnavailable, "INTERNAL", "The account service is unavailable.")
			return
		}
		if isPublicAuthPath(r.Method, r.URL.Path, devEnabled) {
			next.ServeHTTP(w, r)
			return
		}
		parent, err := sessions.ParentFromToken(r.Context(), SessionToken(r))
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Sign in to continue.")
			return
		}
		ctx := context.WithValue(r.Context(), parentContextKey{}, parent)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func isPublicAuthPath(method, path string, devEnabled bool) bool {
	if method != http.MethodPost {
		return false
	}
	switch path {
	case "/api/v1/auth/register", "/api/v1/auth/login", "/api/v1/auth/logout":
		return true
	case "/api/v1/auth/magic-link", "/api/v1/auth/verify":
		return true
	case "/api/v1/dev/session":
		return devEnabled
	default:
		return false
	}
}

// ParentFromContext returns the parent set by RequireParent.
func ParentFromContext(ctx context.Context) (family.Parent, bool) {
	parent, ok := ctx.Value(parentContextKey{}).(family.Parent)
	return parent, ok
}

// SessionToken returns the Bearer token, or the legacy session cookie.
func SessionToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) >= 7 && strings.EqualFold(auth[:7], "Bearer ") {
		token := strings.TrimSpace(auth[7:])
		if token != "" && !strings.ContainsAny(token, " \t\r\n") {
			return token
		}
	}
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// CookieOptions control how an optional session cookie is written.
type CookieOptions struct {
	Secure bool
	Domain string
}

// SetSession stores the session in an HTTP-only cookie (optional legacy path).
func SetSession(w http.ResponseWriter, token string, opts CookieOptions) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Domain:   opts.Domain,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   opts.Secure,
		Expires:  time.Now().UTC().Add(30 * 24 * time.Hour),
		MaxAge:   30 * 24 * 60 * 60,
	})
}

// ClearSession removes the session cookie.
func ClearSession(w http.ResponseWriter, opts CookieOptions) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		Domain:   opts.Domain,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   opts.Secure,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
}
