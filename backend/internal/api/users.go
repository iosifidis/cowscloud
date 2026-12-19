package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"cowscloud/backend/internal/auth"
)

// UsersHandler manages user CRUD endpoints (admin only).
type UsersHandler struct {
	DB *sql.DB
}

type userItem struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FullName  string `json:"full_name"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

type createUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

type updateUserRequest struct {
	FullName string  `json:"full_name"`
	Role     string  `json:"role"`
	IsActive *bool   `json:"is_active"`
	Password *string `json:"password,omitempty"`
}

// List returns all users without password hashes.
func (h *UsersHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(
		r.Context(),
		`SELECT id, username, full_name, role, is_active, created_at FROM users ORDER BY id ASC`,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάγνωσης χρηστών")
		return
	}
	defer func() { _ = rows.Close() }()

	users := make([]userItem, 0)
	for rows.Next() {
		var item userItem
		var isActive int
		if err := rows.Scan(&item.ID, &item.Username, &item.FullName, &item.Role, &isActive, &item.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα επεξεργασίας χρηστών")
			return
		}
		item.IsActive = isActive == 1
		users = append(users, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάγνωσης χρηστών")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

// Create inserts a new user after validating role, password length, and uniqueness.
func (h *UsersHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.FullName = strings.TrimSpace(req.FullName)
	req.Role = strings.TrimSpace(req.Role)

	if req.Username == "" || req.FullName == "" {
		writeError(w, http.StatusBadRequest, "το όνομα χρήστη και το ονοματεπώνυμο είναι υποχρεωτικά")
		return
	}
	if !auth.ValidRoles[req.Role] {
		writeError(w, http.StatusBadRequest, "μη έγκυρος ρόλος χρήστη")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "ο κωδικός πρέπει να έχει τουλάχιστον 8 χαρακτήρες")
		return
	}

	var existingID int64
	err := h.DB.QueryRowContext(r.Context(), `SELECT id FROM users WHERE username = ?`, req.Username).Scan(&existingID)
	if err == nil {
		writeError(w, http.StatusConflict, "το όνομα χρήστη υπάρχει ήδη")
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "σφάλμα ελέγχου χρήστη")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα κρυπτογράφησης κωδικού")
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		`INSERT INTO users (username, password_hash, full_name, role, is_active) VALUES (?, ?, ?, ?, 1)`,
		req.Username, hash, req.FullName, req.Role,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "το όνομα χρήστη υπάρχει ήδη")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα δημιουργίας χρήστη")
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης χρήστη")
		return
	}

	item, err := h.getUserByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης χρήστη")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// Update modifies an existing user's full_name, role, is_active, and optionally password.
func (h *UsersHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό χρήστη")
		return
	}

	var req updateUserRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Role = strings.TrimSpace(req.Role)

	if req.FullName == "" {
		writeError(w, http.StatusBadRequest, "το ονοματεπώνυμο είναι υποχρεωτικό")
		return
	}
	if !auth.ValidRoles[req.Role] {
		writeError(w, http.StatusBadRequest, "μη έγκυρος ρόλος χρήστη")
		return
	}
	if req.IsActive == nil {
		writeError(w, http.StatusBadRequest, "η κατάσταση ενεργοποίησης είναι υποχρεωτική")
		return
	}

	actor, ok := auth.UserFromContext(r.Context())
	if ok && actor.ID == id {
		if !*req.IsActive {
			writeError(w, http.StatusBadRequest, "δεν μπορείτε να απενεργοποιήσετε τον εαυτό σας")
			return
		}
		if req.Role != "admin" {
			writeError(w, http.StatusBadRequest, "δεν μπορείτε να αφαιρέσετε τον ρόλο διαχειριστή από τον εαυτό σας")
			return
		}
	}

	// Ensure target user exists.
	if _, err := h.getUserByID(r, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "ο χρήστης δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα αναζήτησης χρήστη")
		return
	}

	isActiveInt := 0
	if *req.IsActive {
		isActiveInt = 1
	}

	if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
		if len(*req.Password) < 8 {
			writeError(w, http.StatusBadRequest, "ο κωδικός πρέπει να έχει τουλάχιστον 8 χαρακτήρες")
			return
		}
		hash, err := auth.HashPassword(*req.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα κρυπτογράφησης κωδικού")
			return
		}
		_, err = h.DB.ExecContext(
			r.Context(),
			`UPDATE users SET full_name = ?, role = ?, is_active = ?, password_hash = ? WHERE id = ?`,
			req.FullName, req.Role, isActiveInt, hash, id,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα ενημέρωσης χρήστη")
			return
		}
	} else {
		_, err = h.DB.ExecContext(
			r.Context(),
			`UPDATE users SET full_name = ?, role = ?, is_active = ? WHERE id = ?`,
			req.FullName, req.Role, isActiveInt, id,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "σφάλμα ενημέρωσης χρήστη")
			return
		}
	}

	updated, err := h.getUserByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης χρήστη")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *UsersHandler) getUserByID(r *http.Request, id int64) (userItem, error) {
	var item userItem
	var isActive int
	err := h.DB.QueryRowContext(
		r.Context(),
		`SELECT id, username, full_name, role, is_active, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&item.ID, &item.Username, &item.FullName, &item.Role, &isActive, &item.CreatedAt)
	item.IsActive = isActive == 1
	return item, err
}
