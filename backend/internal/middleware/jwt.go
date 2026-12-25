package middleware

import (
	"context"
	"net/http"
	"strings"

	"sudosecure/backend/internal/auth"
	"sudosecure/backend/internal/db"
)

// JWTAuthMiddleware validates JWT tokens
func JWTAuthMiddleware(repo *db.Repository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
				return
			}

			claims, err := auth.VerifyToken(parts[1])
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			// Verify user exists
			exists, err := repo.UserExists(claims.Username)
			if err != nil || !exists {
				http.Error(w, "User not found", http.StatusUnauthorized)
				return
			}

			// Add username and is_root to request context
			ctx := context.WithValue(r.Context(), "username", claims.Username)
			ctx = context.WithValue(ctx, "is_root", claims.IsRoot)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUsernameFromContext extracts username from request context
func GetUsernameFromContext(r *http.Request) string {
	username, ok := r.Context().Value("username").(string)
	if !ok {
		return ""
	}
	return username
}

// GetIsRootFromContext extracts is_root from request context
func GetIsRootFromContext(r *http.Request) bool {
	isRoot, ok := r.Context().Value("is_root").(bool)
	if !ok {
		return false
	}
	return isRoot
}

// GetClientIP extracts client IP from request
func GetClientIP(r *http.Request) string {
	// Try X-Forwarded-For header first (for proxies)
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	// Fall back to RemoteAddr
	return strings.Split(r.RemoteAddr, ":")[0]
}
