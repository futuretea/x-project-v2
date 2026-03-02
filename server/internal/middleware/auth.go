package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/futuretea/x-project-v2/server/internal/config"
)

const tauriSecretCookieName = "xproject_secret"

// TauriAuth validates Tauri secret from header, cookie or query string.
// Only active when cfg.TauriMode is true.
func TauriAuth(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !cfg.TauriMode {
				next.ServeHTTP(w, r)
				return
			}

			secret := extractSecret(r)
			if secret == "" {
				http.Error(w, `{"error":"Tauri authentication required"}`, http.StatusUnauthorized)
				return
			}

			// Constant-time comparison to prevent timing attacks
			if subtle.ConstantTimeCompare([]byte(secret), []byte(cfg.TauriSecret)) != 1 {
				http.Error(w, `{"error":"Invalid Tauri secret"}`, http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// extractSecret extracts secret from query parameter (primary) or cookie (fallback).
func extractSecret(r *http.Request) string {
	// Check query parameter first (Tauri WebView uses this)
	if token := r.URL.Query().Get("token"); token != "" {
		return strings.TrimSpace(token)
	}
	// Fallback to cookie
	if cookie, err := r.Cookie(tauriSecretCookieName); err == nil {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}
