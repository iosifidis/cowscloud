package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"cowscloud/backend/internal/auth"
)

// NotesHandler manages cow observation notes.
type NotesHandler struct {
	DB *sql.DB
}

// NoteEntry represents a note joined with its author's display name.
type NoteEntry struct {
	ID         int64   `json:"id"`
	CowID      int64   `json:"cow_id"`
	AuthorID   *int64  `json:"author_id"`
	AuthorName *string `json:"author_name"`
	Content    string  `json:"content"`
	NoteDate   string  `json:"note_date"`
	CreatedAt  string  `json:"created_at"`
}

type createNoteRequest struct {
	Content  string `json:"content"`
	NoteDate string `json:"note_date"`
}

// Create adds a new note for a cow, recording the authenticated user as author.
func (h *NotesHandler) Create(w http.ResponseWriter, r *http.Request) {
	cowID, ok := parsePositiveID(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusBadRequest, "μη έγκυρο αναγνωριστικό ζώου")
		return
	}

	var exists int64
	if err := h.DB.QueryRowContext(r.Context(), `SELECT id FROM cows WHERE id = ?`, cowID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "το ζώο δεν βρέθηκε")
			return
		}
		writeError(w, http.StatusInternalServerError, "σφάλμα αναζήτησης ζώου")
		return
	}

	var req createNoteRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "μη έγκυρα δεδομένα αιτήματος")
		return
	}

	req.Content = strings.TrimSpace(req.Content)
	req.NoteDate = strings.TrimSpace(req.NoteDate)

	if req.Content == "" {
		writeError(w, http.StatusBadRequest, "το περιεχόμενο της παρατήρησης είναι υποχρεωτικό")
		return
	}
	if req.NoteDate == "" {
		req.NoteDate = time.Now().Format("2006-01-02")
	} else if !isValidISODate(req.NoteDate) {
		writeError(w, http.StatusBadRequest, "η ημερομηνία παρατήρησης πρέπει να είναι σε μορφή YYYY-MM-DD")
		return
	}

	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "μη εξουσιοδοτημένη πρόσβαση")
		return
	}

	res, err := h.DB.ExecContext(
		r.Context(),
		`INSERT INTO notes (cow_id, author_id, content, note_date) VALUES (?, ?, ?, ?)`,
		cowID, user.ID, req.Content, req.NoteDate,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα αποθήκευσης παρατήρησης")
		return
	}

	noteID, err := res.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης παρατήρησης")
		return
	}

	var entry NoteEntry
	err = h.DB.QueryRowContext(
		r.Context(),
		`SELECT n.id, n.cow_id, n.author_id, u.full_name, n.content, n.note_date, n.created_at
		 FROM notes n
		 LEFT JOIN users u ON u.id = n.author_id
		 WHERE n.id = ?`,
		noteID,
	).Scan(&entry.ID, &entry.CowID, &entry.AuthorID, &entry.AuthorName, &entry.Content, &entry.NoteDate, &entry.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "σφάλμα ανάκτησης παρατήρησης")
		return
	}

	writeJSON(w, http.StatusCreated, entry)
}

func fetchNotesForCow(ctx context.Context, conn *sql.DB, cowID int64) ([]NoteEntry, error) {
	rows, err := conn.QueryContext(
		ctx,
		`SELECT n.id, n.cow_id, n.author_id, u.full_name, n.content, n.note_date, n.created_at
		 FROM notes n
		 LEFT JOIN users u ON u.id = n.author_id
		 WHERE n.cow_id = ?
		 ORDER BY n.note_date DESC, n.id DESC`,
		cowID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]NoteEntry, 0)
	for rows.Next() {
		var e NoteEntry
		if err := rows.Scan(&e.ID, &e.CowID, &e.AuthorID, &e.AuthorName, &e.Content, &e.NoteDate, &e.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, rows.Err()
}
