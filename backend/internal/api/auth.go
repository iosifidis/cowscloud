package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"cowscloud/backend/internal/auth"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	DB     *sql.DB
	Tokens *auth.TokenManager
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type authUserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

type loginResponse struct {
	User  authUserResponse `json:"user"`
	Token string           `json:"token"`
}

// Login authenticates a user and sets an HttpOnly session cookie + returns a JWT token.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		writeError(w, http.StatusUnauthorized, "λάθος όνομα χρήστη ή κωδικός")
		return
	}

	var u auth.User
	var passwordHash string
	var isActive int
	err := h.DB.QueryRowContext(
		r.Context(),
		`SELECT id, username, password_hash, full_name, role, is_active FROM users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &passwordHash, &u.FullName, &u.Role, &isActive)

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusInternalServerError, "σφάλμα εξυπηρετητή")
			return
		}
		writeError(w, http.StatusUnauthorized, "λάθος όνομα χρήστη ή κωδικός")
		return
	}

	if isActive != 1 {
		writeError(w, http.StatusUnauthorized, "λάθος όνομα χρήστη ή κωδικός")
		return
	}

	if err := auth.CheckPassword(passwordHash, req.Password); err != nil {
		writeError(w, http.StatusUnauthorized, "λάθος όνομα χρήστη ή κωδικός")
		return
	}

	token, err := h.Tokens.Sign(u, auth.DefaultTokenTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "αδυναμία δημιουργίας συνεδρίας")
		return
	}

	auth.SetSessionCookie(w, token, int(auth.DefaultTokenTTL.Seconds()))
	writeJSON(w, http.StatusOK, loginResponse{
		User: authUserResponse{
			ID:       u.ID,
			Username: u.Username,
			FullName: u.FullName,
			Role:     u.Role,
		},
		Token: token,
	})
}

// Logout clears the session cookie.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	auth.SetSessionCookie(w, "", -1)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Me returns the currently authenticated user.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "μη εξουσιοδοτημένη πρόσβαση")
		return
	}

	writeJSON(w, http.StatusOK, authUserResponse{
		ID:       u.ID,
		Username: u.Username,
		FullName: u.FullName,
		Role:     u.Role,
	})
}
