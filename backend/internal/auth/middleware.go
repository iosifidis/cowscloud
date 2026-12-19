package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

type contextKey string

const userContextKey contextKey = "auth_user"

// ContextWithUser attaches an authenticated User to ctx.
func ContextWithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userContextKey, u)
}

// UserFromContext retrieves the authenticated User from ctx, if present.
func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userContextKey).(User)
	return u, ok
}

// ExtractToken reads a bearer token from Authorization header or the session cookie.
func ExtractToken(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if authHeader != "" {
		const prefix = "Bearer "
		if len(authHeader) > len(prefix) && strings.EqualFold(authHeader[:len(prefix)], prefix) {
			return strings.TrimSpace(authHeader[len(prefix):])
		}
	}

	if cookie, err := r.Cookie(SessionCookieName); err == nil {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}

// SetSessionCookie writes (or clears when maxAge < 0) the HttpOnly session cookie.
func SetSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
	})
}

// RequireAuth verifies the request token and loads the active user into context.
func RequireAuth(conn *sql.DB, tm *TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenStr := ExtractToken(r)
			if tokenStr == "" {
				writeJSONError(w, http.StatusUnauthorized, "μη εξουσιοδοτημένη πρόσβαση")
				return
			}

			claims, err := tm.Verify(tokenStr)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "μη έγκυρο ή ληγμένο token")
				return
			}

			var u User
			var isActive int
			err = conn.QueryRowContext(
				r.Context(),
				`SELECT id, username, full_name, role, is_active FROM users WHERE id = ?`,
				claims.Sub,
			).Scan(&u.ID, &u.Username, &u.FullName, &u.Role, &isActive)
			if err != nil || isActive != 1 {
				writeJSONError(w, http.StatusUnauthorized, "μη εξουσιοδοτημένη πρόσβαση")
				return
			}
			u.IsActive = true

			ctx := ContextWithUser(r.Context(), u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole ensures the authenticated user has one of the allowed RBAC roles.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := UserFromContext(r.Context())
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "μη εξουσιοδοτημένη πρόσβαση")
				return
			}
			if !allowed[u.Role] {
				writeJSONError(w, http.StatusForbidden, "δεν έχετε δικαίωμα πρόσβασης")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
